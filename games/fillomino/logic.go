package fillomino

import (
	"math/bits"
	"slices"
)

type technique int

const (
	techComplete technique = iota
	techSingle
	techExtend
	techJoin
	techFit
	techBottleneck
	techContradiction
	techCount
)

var techniqueNames = [techCount]string{
	techComplete:      "complete",
	techSingle:        "single",
	techExtend:        "extend",
	techJoin:          "join",
	techFit:           "fit",
	techBottleneck:    "bottleneck",
	techContradiction: "contradiction",
}

type logicGrade struct {
	Solved   bool
	Hardest  technique
	Uses     [techCount]int
	Solution grid
}

type logicState struct {
	val  []int
	cand []uint16
}

type logicSolver struct {
	w, n, maxV int
	adj        [][]int

	comp      []int
	compVal   []int
	compStart []int
	order     []int

	mark  []int
	epoch int
	queue []int

	disc, low, sub, cut []int
	visited             []int
	clock               int
	probeAt             int

	places []int
	elims  []uint16
	safe   []uint16
	marked []int
	watch  int
	stale  bool
}

func gradeLogic(givens grid, maxValue int) logicGrade {
	s, st := newLogicSolver(givens, maxValue)
	grade := logicGrade{Hardest: -1}
	trial := logicState{val: make([]int, s.n), cand: make([]uint16, s.n)}
	for {
		t, changed, ok := s.step(st, techContradiction)
		if !ok {
			return grade
		}
		if changed == 0 {
			if !slices.Contains(st.val, 0) {
				grade.Solved = true
				grade.Solution = s.toGrid(st)
				return grade
			}
			if !s.probe(st, trial) {
				return grade
			}
			s.stale = true
			t, changed = techContradiction, 1
		}
		grade.Uses[t] += changed
		grade.Hardest = max(grade.Hardest, t)
	}
}

func newLogicSolver(givens grid, maxValue int) (*logicSolver, logicState) {
	s := newLogicBoard(len(givens[0]), len(givens))
	return s, s.load(givens, maxValue)
}

func newLogicBoard(w, h int) *logicSolver {
	n := w * h
	s := &logicSolver{
		w: w, n: n,
		adj:    make([][]int, n),
		comp:   make([]int, n),
		mark:   make([]int, n),
		disc:   make([]int, n),
		low:    make([]int, n),
		sub:    make([]int, n),
		cut:    make([]int, n),
		places: make([]int, n),
		elims:  make([]uint16, n),
		safe:   make([]uint16, n),
		watch:  -1,
	}
	links := make([]int, 0, 4*n)
	for i := range n {
		x, y := i%w, i/w
		start := len(links)
		if x > 0 {
			links = append(links, i-1)
		}
		if x+1 < w {
			links = append(links, i+1)
		}
		if y > 0 {
			links = append(links, i-w)
		}
		if y+1 < h {
			links = append(links, i+w)
		}
		s.adj[i] = links[start:len(links):len(links)]
	}
	return s
}

func (s *logicSolver) load(givens grid, maxValue int) logicState {
	s.maxV = max(maxValue, maxCellValue(givens))
	s.stale = true
	full := uint16(1<<(s.maxV+1)) - 2
	st := logicState{val: make([]int, s.n), cand: make([]uint16, s.n)}
	for i := range s.n {
		v := givens[i/s.w][i%s.w]
		st.val[i] = v
		st.cand[i] = full
		if v != 0 {
			st.cand[i] = 1 << v
		}
	}
	return st
}

func (s *logicSolver) toGrid(st logicState) grid {
	g := newGrid(s.w, s.n/s.w)
	for i, v := range st.val {
		g[i/s.w][i%s.w] = v
	}
	return g
}

func (s *logicSolver) step(st logicState, limit technique) (technique, int, bool) {
	if !s.refresh(st) {
		return 0, 0, false
	}
	for t := range limit {
		changed, ok := s.run(st, t)
		if !ok {
			return 0, 0, false
		}
		if changed > 0 {
			return t, changed, true
		}
	}
	return 0, 0, true
}

func (s *logicSolver) run(st logicState, t technique) (int, bool) {
	for _, i := range s.marked {
		s.places[i] = 0
		s.elims[i] = 0
	}
	s.marked = s.marked[:0]
	switch t {
	case techComplete:
		s.surroundComplete(st)
	case techSingle:
		s.placeSingles(st)
	case techExtend:
		s.extendSingleExit(st)
	case techJoin:
		s.blockOversizedJoins(st)
	case techFit:
		s.blockUnfittable(st)
	case techBottleneck:
		s.fillBottlenecks(st)
	}
	return s.apply(st)
}

func (s *logicSolver) apply(st logicState) (int, bool) {
	changed := 0
	for _, i := range s.marked {
		if v := s.places[i]; v > 0 {
			if st.cand[i]&(1<<v) == 0 {
				return 0, false
			}
			if st.val[i] == 0 {
				st.val[i] = v
				st.cand[i] = 1 << v
				changed++
				s.join(st, i, v)
			}
			continue
		}
		if s.places[i] < 0 {
			return 0, false
		}
		if e := st.cand[i] & s.elims[i]; e != 0 {
			st.cand[i] &^= e
			changed += bits.OnesCount16(e)
			if st.cand[i] == 0 {
				return 0, false
			}
		}
	}
	return changed, true
}

// join adds a newly placed cell to the component table, merging it with
// any same-valued neighbors, so a placement does not force a full rebuild.
func (s *logicSolver) join(st logicState, i, v int) {
	if s.stale {
		return
	}
	start := len(s.order)
	for _, j := range s.adj[i] {
		if st.val[j] != v || s.comp[j] < 0 || s.compVal[s.comp[j]] == 0 {
			continue
		}
		c := s.comp[j]
		s.order = append(s.order, s.compCells(c)...)
		s.compVal[c] = 0
	}
	s.order = append(s.order, i)
	if len(s.order)-start > v {
		s.stale = true
		return
	}
	id := len(s.compVal)
	for _, j := range s.order[start:] {
		s.comp[j] = id
	}
	s.compVal = append(s.compVal, v)
	s.compStart = append(s.compStart, len(s.order))
}

func (s *logicSolver) place(i, v int) {
	if s.places[i] != 0 && s.places[i] != v {
		s.places[i] = -1
		return
	}
	s.touch(i)
	s.places[i] = v
}

func (s *logicSolver) elim(i int, mask uint16) {
	s.touch(i)
	s.elims[i] |= mask
}

func (s *logicSolver) touch(i int) {
	if s.places[i] == 0 && s.elims[i] == 0 {
		s.marked = append(s.marked, i)
	}
}

func (s *logicSolver) refresh(st logicState) bool {
	if s.stale && !s.components(st) {
		return false
	}
	for c := range s.compVal {
		if s.compSize(c) < s.compVal[c] && s.reach(st, c) < s.compVal[c] {
			return false
		}
	}
	return true
}

func (s *logicSolver) components(st logicState) bool {
	s.stale = false
	for i := range s.n {
		s.comp[i] = -1
		if st.val[i] == 0 && st.cand[i] == 0 {
			return false
		}
	}
	s.compVal = s.compVal[:0]
	s.compStart = s.compStart[:0]
	s.order = s.order[:0]
	for i := range s.n {
		v := st.val[i]
		if v == 0 || s.comp[i] >= 0 {
			continue
		}
		id := len(s.compVal)
		start := len(s.order)
		s.compVal = append(s.compVal, v)
		s.compStart = append(s.compStart, start)
		s.comp[i] = id
		s.order = append(s.order, i)
		for head := start; head < len(s.order); head++ {
			for _, j := range s.adj[s.order[head]] {
				if st.val[j] == v && s.comp[j] < 0 {
					s.comp[j] = id
					s.order = append(s.order, j)
				}
			}
		}
		if len(s.order)-start > v {
			return false
		}
	}
	s.compStart = append(s.compStart, len(s.order))
	return true
}

func (s *logicSolver) compCells(c int) []int {
	return s.order[s.compStart[c]:s.compStart[c+1]]
}

func (s *logicSolver) compSize(c int) int {
	return s.compStart[c+1] - s.compStart[c]
}

func (s *logicSolver) reach(st logicState, c int) int {
	s.epoch++
	s.queue = append(s.queue[:0], s.compCells(c)...)
	for _, i := range s.queue {
		s.mark[i] = s.epoch
	}
	v := s.compVal[c]
	bit := uint16(1) << v
	for head := 0; head < len(s.queue) && len(s.queue) < v; head++ {
		for _, j := range s.adj[s.queue[head]] {
			if s.mark[j] == s.epoch || st.cand[j]&bit == 0 {
				continue
			}
			s.mark[j] = s.epoch
			s.queue = append(s.queue, j)
		}
	}
	return len(s.queue)
}

func (s *logicSolver) surroundComplete(st logicState) {
	for c, v := range s.compVal {
		if s.compSize(c) != v {
			continue
		}
		bit := uint16(1) << v
		for _, i := range s.compCells(c) {
			for _, j := range s.adj[i] {
				if st.val[j] == 0 && st.cand[j]&bit != 0 {
					s.elim(j, bit)
				}
			}
		}
	}
}

func (s *logicSolver) placeSingles(st logicState) {
	for i := range s.n {
		if st.val[i] == 0 && bits.OnesCount16(st.cand[i]) == 1 {
			s.place(i, bits.TrailingZeros16(st.cand[i]))
		}
	}
}

func (s *logicSolver) extendSingleExit(st logicState) {
	for c, v := range s.compVal {
		if v == 0 || s.compSize(c) == v {
			continue
		}
		exit, exits := -1, 0
		s.epoch++
		for _, i := range s.compCells(c) {
			for _, j := range s.adj[i] {
				if st.val[j] != 0 || st.cand[j]&(1<<v) == 0 || s.mark[j] == s.epoch {
					continue
				}
				s.mark[j] = s.epoch
				exit = j
				exits++
			}
		}
		if exits == 1 {
			s.place(exit, v)
		}
	}
}

func (s *logicSolver) mergedSize(st logicState, i, v int) int {
	size := 1
	var seen [4]int
	n := 0
	for _, j := range s.adj[i] {
		if st.val[j] != v {
			continue
		}
		c := s.comp[j]
		if slices.Contains(seen[:n], c) {
			continue
		}
		seen[n] = c
		n++
		size += s.compSize(c)
	}
	return size
}

func (s *logicSolver) blockOversizedJoins(st logicState) {
	for i := range s.n {
		if st.val[i] != 0 {
			continue
		}
		var near uint16
		for _, j := range s.adj[i] {
			near |= 1 << st.val[j]
		}
		for m := st.cand[i] & near; m != 0; m &= m - 1 {
			v := bits.TrailingZeros16(m)
			if s.mergedSize(st, i, v) > v {
				s.elim(i, 1<<v)
			}
		}
	}
}

func (s *logicSolver) blockUnfittable(st logicState) {
	for v := 2; v <= s.maxV; v++ {
		bit := uint16(1) << v
		s.epoch++
		for i := range s.n {
			if st.val[i] != 0 || st.cand[i]&bit == 0 || s.mark[i] == s.epoch {
				continue
			}
			s.mark[i] = s.epoch
			s.queue = append(s.queue[:0], i)
			for head := 0; head < len(s.queue); head++ {
				for _, j := range s.adj[s.queue[head]] {
					if s.mark[j] != s.epoch && st.cand[j]&bit != 0 {
						s.mark[j] = s.epoch
						s.queue = append(s.queue, j)
					}
				}
			}
			if len(s.queue) >= v {
				continue
			}
			for _, j := range s.queue {
				s.elim(j, bit)
			}
		}
	}
}

func (s *logicSolver) fillBottlenecks(st logicState) {
	for c, v := range s.compVal {
		if v == 0 || s.compSize(c) == v {
			continue
		}
		s.epoch++
		s.clock = 0
		s.visited = s.visited[:0]
		bit := uint16(1) << v
		for _, i := range s.compCells(c) {
			s.mark[i] = s.epoch
			s.disc[i] = 0
		}
		total := s.compSize(c)
		for _, i := range s.compCells(c) {
			for _, j := range s.adj[i] {
				if s.mark[j] != s.epoch && st.cand[j]&bit != 0 {
					s.articulate(st, j, bit)
					total += s.sub[j]
				}
			}
		}
		for _, u := range s.visited {
			if st.val[u] == 0 && total-1-s.cut[u] < v {
				s.place(u, v)
			}
		}
	}
}

func (s *logicSolver) articulate(st logicState, u int, bit uint16) {
	s.mark[u] = s.epoch
	s.clock++
	s.disc[u], s.low[u], s.sub[u], s.cut[u] = s.clock, s.clock, 1, 0
	s.visited = append(s.visited, u)
	for _, w := range s.adj[u] {
		if st.cand[w]&bit == 0 {
			continue
		}
		if s.mark[w] != s.epoch {
			s.articulate(st, w, bit)
			s.sub[u] += s.sub[w]
			s.low[u] = min(s.low[u], s.low[w])
			if s.low[w] >= s.disc[u] {
				s.cut[u] += s.sub[w]
			}
			continue
		}
		s.low[u] = min(s.low[u], s.disc[w])
	}
}

func (s *logicSolver) probe(st, trial logicState) bool {
	return s.probeWith(st, trial, techFit) || s.probeWith(st, trial, techContradiction)
}

func (s *logicSolver) probeWith(st, trial logicState, limit technique) bool {
	clear(s.safe)
	s.stale = true
	if !s.components(st) {
		return false
	}
	base := s.saveComponents()
	for want := 2; want <= s.maxV; want++ {
		for k := range s.n {
			i := (s.probeAt + k) % s.n
			if st.val[i] != 0 || bits.OnesCount16(st.cand[i]) != want {
				continue
			}
			for m := st.cand[i] &^ s.safe[i]; m != 0; m &= m - 1 {
				v := bits.TrailingZeros16(m)
				copy(trial.val, st.val)
				copy(trial.cand, st.cand)
				trial.val[i] = v
				trial.cand[i] = 1 << v
				s.restoreComponents(base)
				s.join(trial, i, v)
				if !s.settle(trial, limit) {
					st.cand[i] &^= 1 << v
					s.probeAt = i
					return true
				}
				for j, w := range trial.val {
					if st.val[j] == 0 {
						s.safe[j] |= 1 << w
					}
				}
			}
		}
	}
	return false
}

type componentTable struct {
	comp, compVal, compStart, order []int
}

func (s *logicSolver) saveComponents() componentTable {
	return componentTable{
		comp:      slices.Clone(s.comp),
		compVal:   slices.Clone(s.compVal),
		compStart: slices.Clone(s.compStart),
		order:     slices.Clone(s.order),
	}
}

func (s *logicSolver) restoreComponents(t componentTable) {
	copy(s.comp, t.comp)
	s.compVal = append(s.compVal[:0], t.compVal...)
	s.compStart = append(s.compStart[:0], t.compStart...)
	s.order = append(s.order[:0], t.order...)
	s.stale = false
}

func (s *logicSolver) propagate(st logicState) bool {
	return s.propagateWith(st, techContradiction)
}

func (s *logicSolver) propagateWith(st logicState, limit technique) bool {
	s.stale = true
	return s.settle(st, limit)
}

// settle sweeps until nothing changes, starting from the current
// component table.
func (s *logicSolver) settle(st logicState, limit technique) bool {
	for {
		changed, ok := s.sweep(st, limit)
		if !ok {
			return false
		}
		if changed == 0 {
			return true
		}
	}
}

func (s *logicSolver) sweep(st logicState, limit technique) (int, bool) {
	total := 0
	if !s.refresh(st) {
		return 0, false
	}
	for t := range limit {
		if s.stale && !s.components(st) {
			return 0, false
		}
		changed, ok := s.run(st, t)
		if !ok {
			return 0, false
		}
		if s.watch >= 0 && changed > 0 && bits.OnesCount16(st.cand[s.watch]) == 1 {
			return 0, true
		}
		total += changed
	}
	return total, true
}

func (s *logicSolver) keepsUnique(givens grid, maxValue int, cell point, value, budget int) bool {
	old := givens[cell.y][cell.x]
	givens[cell.y][cell.x] = 0
	st := s.load(givens, maxValue)
	givens[cell.y][cell.x] = old
	// The givens without cell still have their solution, and every
	// technique is sound, so once the cell is fixed it holds its value
	// and the rest of the propagation cannot change the answer.
	i := cell.y*s.w + cell.x
	s.watch = i
	ok := s.propagate(st)
	s.watch = -1
	if !ok {
		return false
	}
	for m := st.cand[i] &^ (1 << value); m != 0; m &= m - 1 {
		v := bits.TrailingZeros16(m)
		child := logicState{val: slices.Clone(st.val), cand: slices.Clone(st.cand)}
		child.val[i] = v
		child.cand[i] = 1 << v
		if s.count(child, 1, &budget) > 0 {
			return false
		}
	}
	return true
}

func (s *logicSolver) count(st logicState, limit int, budget *int) int {
	*budget--
	if *budget < 0 {
		return limit
	}
	if !s.propagate(st) {
		return 0
	}
	cell, best := -1, 17
	for i := range s.n {
		if st.val[i] == 0 {
			if c := bits.OnesCount16(st.cand[i]); c < best {
				cell, best = i, c
			}
		}
	}
	if cell < 0 {
		return 1
	}
	total := 0
	for m := st.cand[cell]; m != 0; m &= m - 1 {
		v := bits.TrailingZeros16(m)
		child := logicState{val: slices.Clone(st.val), cand: slices.Clone(st.cand)}
		child.val[cell] = v
		child.cand[cell] = 1 << v
		total += s.count(child, limit-total, budget)
		if total >= limit {
			return total
		}
	}
	return total
}
