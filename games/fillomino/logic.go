package fillomino

import (
	"math"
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
	Solved bool
	// Capped is set when grading stopped early because the effort passed
	// the cap given to gradeLogicCapped.
	Capped   bool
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

	// dirty[t] holds the values whose candidates or components changed
	// since technique t last ran on this state; dirty[techCount] does the
	// same for refresh's reach check. A value-v deduction depends only on
	// where v is still possible and on v's components, so a clean value
	// has nothing new to give and is skipped.
	dirty [techCount + 1]uint16
	// full[t] holds the dirty values technique t must rescan everywhere;
	// for the rest, fit and bottleneck look only near touched cells.
	full [techCount + 1]uint16
	// touched[t] marks, per value, the cells whose candidates changed since
	// technique t (or refresh, at techCount) last ran: bit v*words*64 + cell.
	touched     [techCount + 1][]uint64
	scratch     []uint64
	words       int
	regionMark  []int
	regionEpoch [16]int
	regionClock int
	compSeen    []int
	compClock   int
}

func gradeLogic(givens grid, maxValue int) logicGrade {
	return gradeLogicCapped(givens, maxValue, math.Inf(1))
}

// gradeLogicCapped grades like gradeLogic but stops once the weighted
// effort reaches effortCap: past that point every rating is the same, and
// the hardest puzzles spend most of their grading time there.
func gradeLogicCapped(givens grid, maxValue int, effortCap float64) logicGrade {
	s, st := newLogicSolver(givens, maxValue)
	effort := 0.0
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
			s.dirtyAll()
			t, changed = techContradiction, 1
		}
		grade.Uses[t] += changed
		grade.Hardest = max(grade.Hardest, t)
		effort += techniqueEffort[t] * float64(changed)
		if effort >= effortCap {
			grade.Capped = true
			return grade
		}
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
	s.words = (n + 63) / 64
	for t := range s.touched {
		s.touched[t] = make([]uint64, 16*s.words)
	}
	s.compSeen = make([]int, n)
	s.scratch = make([]uint64, 16*s.words)
	s.regionMark = make([]int, n)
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
	s.dirtyAll()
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
	vals, full := s.dirty[t], s.full[t]
	s.dirty[t], s.full[t] = 0, 0
	near := s.takeTouched(int(t))
	switch t {
	case techComplete:
		s.surroundComplete(st, vals, full, near)
	case techSingle:
		s.placeSingles(st, vals, full, near)
	case techExtend:
		s.extendSingleExit(st, vals, full, near)
	case techJoin:
		s.blockOversizedJoins(st, vals, full, near)
	case techFit:
		s.blockUnfittable(st, vals, full, near)
	case techBottleneck:
		s.fillBottlenecks(st, vals, full, near)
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
				s.markCell(i, st.cand[i])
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
			s.markCell(i, e)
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

// markDirty makes every technique rescan the values in vals everywhere.
func (s *logicSolver) markDirty(vals uint16) {
	for t := range s.dirty {
		s.dirty[t] |= vals
		s.full[t] |= vals
	}
}

// markCell records that the values in vals changed at cell i.
func (s *logicSolver) markCell(i int, vals uint16) {
	for t := range s.dirty {
		s.dirty[t] |= vals
	}
	w, bit := i>>6, uint64(1)<<(i&63)
	for m := vals; m != 0; m &= m - 1 {
		k := bits.TrailingZeros16(m)*s.words + w
		for t := range s.touched {
			s.touched[t][k] |= bit
		}
	}
}

// takeTouched hands technique t its touched cells and clears them.
func (s *logicSolver) takeTouched(t int) []uint64 {
	copy(s.scratch, s.touched[t])
	clear(s.touched[t])
	return s.scratch
}

// nextComps starts a fresh set for seenComp.
func (s *logicSolver) nextComps() {
	s.compClock++
}

// seenComp reports whether component c is already in the current set, and
// adds it.
func (s *logicSolver) seenComp(c int) bool {
	if s.compSeen[c] == s.compClock {
		return true
	}
	s.compSeen[c] = s.compClock
	return false
}

// forCompsNear calls f once for each component of value v that contains a
// touched cell or borders one.
func (s *logicSolver) forCompsNear(st logicState, near []uint64, v int, f func(c int)) {
	s.nextComps()
	visit := func(i int) {
		if st.val[i] == v && s.comp[i] >= 0 && !s.seenComp(s.comp[i]) {
			f(s.comp[i])
		}
	}
	s.forTouched(near, v, func(x int) {
		visit(x)
		for _, j := range s.adj[x] {
			visit(j)
		}
	})
}

// beginDirty forgets all changes, for a state at a fixed point.
func (s *logicSolver) beginDirty() {
	s.dirty = [techCount + 1]uint16{}
	s.full = [techCount + 1]uint16{}
	for t := range s.touched {
		clear(s.touched[t])
	}
}

// forTouched calls f for each cell marked for value v in near.
func (s *logicSolver) forTouched(near []uint64, v int, f func(i int)) {
	for w, word := range near[v*s.words : (v+1)*s.words] {
		for ; word != 0; word &= word - 1 {
			f(w<<6 | bits.TrailingZeros64(word))
		}
	}
}

func (s *logicSolver) dirtyAll() {
	s.markDirty(^uint16(0))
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
	vals := s.dirty[techCount]
	for c, v := range s.compVal {
		if vals>>v&1 != 0 && s.compSize(c) < v && s.reach(st, c) < v {
			return false
		}
	}
	s.dirty[techCount], s.full[techCount] = 0, 0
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

func (s *logicSolver) surroundComplete(st logicState, vals, full uint16, near []uint64) {
	surround := func(c, v int) {
		if s.compSize(c) != v {
			return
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
	for c, v := range s.compVal {
		if full>>v&1 != 0 {
			surround(c, v)
		}
	}
	// A component only becomes complete when a v lands in it.
	for m := vals &^ full; m != 0; m &= m - 1 {
		v := bits.TrailingZeros16(m)
		s.forCompsNear(st, near, v, func(c int) { surround(c, v) })
	}
}

func (s *logicSolver) placeSingles(st logicState, vals, full uint16, near []uint64) {
	single := func(i int) {
		if st.val[i] == 0 && bits.OnesCount16(st.cand[i]) == 1 {
			s.place(i, bits.TrailingZeros16(st.cand[i]))
		}
	}
	if full != 0 {
		for i := range s.n {
			single(i)
		}
		return
	}
	for m := vals; m != 0; m &= m - 1 {
		s.forTouched(near, bits.TrailingZeros16(m), single)
	}
}

func (s *logicSolver) extendSingleExit(st logicState, vals, full uint16, near []uint64) {
	for c, v := range s.compVal {
		if full>>v&1 != 0 {
			s.extendFrom(st, c, v)
		}
	}
	// Exits change only where a cell next to the component lost v, or
	// where the component grew.
	for m := vals &^ full; m != 0; m &= m - 1 {
		v := bits.TrailingZeros16(m)
		s.forCompsNear(st, near, v, func(c int) { s.extendFrom(st, c, v) })
	}
}

func (s *logicSolver) extendFrom(st logicState, c, v int) {
	{
		if v == 0 || s.compSize(c) == v {
			return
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

func (s *logicSolver) blockOversizedJoins(st logicState, vals, full uint16, near []uint64) {
	join := func(i int, mask uint16) {
		if st.val[i] != 0 {
			return
		}
		var around uint16
		for _, j := range s.adj[i] {
			around |= 1 << st.val[j]
		}
		for m := st.cand[i] & around & mask; m != 0; m &= m - 1 {
			v := bits.TrailingZeros16(m)
			if s.mergedSize(st, i, v) > v {
				s.elim(i, 1<<v)
			}
		}
	}
	if full != 0 {
		for i := range s.n {
			join(i, vals)
		}
		return
	}
	// A merge only gets too big when a component next to the cell grew.
	for m := vals; m != 0; m &= m - 1 {
		v := bits.TrailingZeros16(m)
		s.forTouched(near, v, func(x int) {
			if st.val[x] != v || s.comp[x] < 0 {
				return
			}
			for _, i := range s.compCells(s.comp[x]) {
				for _, j := range s.adj[i] {
					join(j, 1<<v)
				}
			}
		})
	}
}

func (s *logicSolver) blockUnfittable(st logicState, vals, full uint16, near []uint64) {
	for v := 2; v <= s.maxV; v++ {
		bit := uint16(1) << v
		if vals&bit == 0 {
			continue
		}
		// Each flood gets its own epoch. A flood stops once it holds v cells
		// or touches a cell an earlier flood for this value reached: that
		// earlier flood stopped early too, so the shared component is big
		// enough. Only small components are walked in full.
		base := s.epoch + 1
		flood := func(i int) {
			if st.cand[i]&bit == 0 || s.mark[i] >= base {
				return
			}
			s.epoch++
			s.mark[i] = s.epoch
			s.queue = append(s.queue[:0], i)
			big := false
			for head := 0; head < len(s.queue) && !big; head++ {
				for _, j := range s.adj[s.queue[head]] {
					if st.cand[j]&bit == 0 || s.mark[j] == s.epoch {
						continue
					}
					if s.mark[j] >= base || len(s.queue)+1 >= v {
						big = true
						break
					}
					s.mark[j] = s.epoch
					s.queue = append(s.queue, j)
				}
			}
			if big || len(s.queue) >= v {
				return
			}
			// Only a component with an open cell can lose v; one made
			// of placed cells alone is refresh's to judge.
			open := false
			for _, j := range s.queue {
				open = open || st.val[j] == 0
			}
			if !open {
				return
			}
			for _, j := range s.queue {
				s.elim(j, bit)
			}
		}
		if full&bit != 0 {
			for i := range s.n {
				if st.val[i] == 0 {
					flood(i)
				}
			}
			continue
		}
		// Only components next to a cell that lost v can have shrunk.
		s.forTouched(near, v, func(x int) {
			for _, j := range s.adj[x] {
				flood(j)
			}
		})
	}
}

func (s *logicSolver) fillBottlenecks(st logicState, vals, full uint16, near []uint64) {
	// A component's bottlenecks depend only on the region of cells that
	// can still hold v around it, so outside a full rescan only regions
	// containing or next to a touched cell are revisited.
	for v := 2; v <= s.maxV; v++ {
		bit := uint16(1) << v
		if vals&bit == 0 || full&bit != 0 {
			continue
		}
		s.regionClock++
		s.regionEpoch[v] = s.regionClock
		mark := func(i int) {
			if st.cand[i]&bit == 0 || s.regionMark[i] == s.regionClock {
				return
			}
			s.regionMark[i] = s.regionClock
			s.queue = append(s.queue[:0], i)
			for head := 0; head < len(s.queue); head++ {
				for _, j := range s.adj[s.queue[head]] {
					if st.cand[j]&bit != 0 && s.regionMark[j] != s.regionClock {
						s.regionMark[j] = s.regionClock
						s.queue = append(s.queue, j)
					}
				}
			}
		}
		s.forTouched(near, v, func(x int) {
			mark(x)
			for _, j := range s.adj[x] {
				mark(j)
			}
		})
	}
	for c, v := range s.compVal {
		if vals>>v&1 == 0 || v == 0 || s.compSize(c) == v {
			continue
		}
		if full>>v&1 == 0 && s.regionMark[s.compCells(c)[0]] != s.regionEpoch[v] {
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
				// st is at a fixed point of every technique below limit,
				// so only the values this placement touched can move.
				s.beginDirty()
				s.markCell(i, st.cand[i])
				if !s.settleDirty(trial, limit) {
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

// settle runs the techniques to a fixed point, starting from the current
// component table. After any change it returns to the cheapest technique,
// so the costly ones (fit, bottleneck) run only once the cheap ones stall.
// The techniques only ever remove candidates, so the fixed point is the
// same in any order; this order just reaches it with less work.
func (s *logicSolver) settle(st logicState, limit technique) bool {
	s.beginDirty()
	s.dirtyAll()
	return s.settleDirty(st, limit)
}

// settleDirty is settle for a state that was at a fixed point apart from
// the changes recorded since beginDirty.
func (s *logicSolver) settleDirty(st logicState, limit technique) bool {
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
	s.beginDirty()
	s.dirtyAll()
	return s.keepsUniqueFrom(st, cell.y*s.w+cell.x, value, budget, nil)
}

// keepsUniqueFrom reports whether cell i, empty in st, can only hold value.
// st must be at a fixed point apart from the changes recorded since
// beginDirty.
//
// When solution is non-nil, each alternative value first gets a cheap
// local search: every open cell far from i is pinned to solution, and any
// full solution found there is a real second solution. That answers false
// exactly when the full search would (a second solution means it can't
// refute every alternative), without the full search's long dives.
func (s *logicSolver) keepsUniqueFrom(st logicState, i, value, budget int, solution []int) bool {
	// The givens without cell still have their solution, and every
	// technique is sound, so once the cell is fixed it holds its value
	// and the rest of the propagation cannot change the answer.
	s.watch = i
	s.stale = true
	ok := s.settleDirty(st, techContradiction)
	s.watch = -1
	if !ok {
		return false
	}
	for m := st.cand[i] &^ (1 << value); m != 0; m &= m - 1 {
		v := bits.TrailingZeros16(m)
		child := logicState{val: slices.Clone(st.val), cand: slices.Clone(st.cand)}
		child.val[i] = v
		child.cand[i] = 1 << v
		if solution != nil && s.localWitness(child, i, st.cand[i], solution) {
			return false
		}
		// Without an early exit the propagation above ran to a fixed point,
		// so the child only needs re-checking around i.
		s.beginDirty()
		s.markCell(i, st.cand[i])
		if s.count(child, 1, &budget) > 0 {
			return false
		}
	}
	return true
}

const (
	witnessRadius = 3
	witnessBudget = 8
)

// localWitness looks for a full solution of child that matches solution
// everywhere beyond witnessRadius of cell i. child is left unchanged.
func (s *logicSolver) localWitness(child logicState, i int, changed uint16, solution []int) bool {
	local := logicState{val: slices.Clone(child.val), cand: slices.Clone(child.cand)}
	s.beginDirty()
	s.markCell(i, changed)
	cx, cy := i%s.w, i/s.w
	for j := range s.n {
		if local.val[j] != 0 {
			continue
		}
		dx, dy := j%s.w-cx, j/s.w-cy
		if max(dx, -dx)+max(dy, -dy) <= witnessRadius {
			continue
		}
		v := solution[j]
		if local.cand[j]&(1<<v) == 0 {
			return false
		}
		s.markCell(j, local.cand[j])
		local.val[j] = v
		local.cand[j] = 1 << v
	}
	budget := witnessBudget
	return s.count(local, 1, &budget) > 0 && budget >= 0
}

// uniquenessChecker answers keepsUnique for a run of removals that visit
// cells in a fixed order. Propagating the givens from scratch for every
// cell repeats most of the work, so it propagates once per block with the
// block's cells all blank, then for each check places the block's other
// clues still standing and continues from there. The techniques only
// remove candidates, so this reaches the same fixed point as a fresh load.
type uniquenessChecker struct {
	s          *logicSolver
	maxValue   int
	order      []point
	solution   []int
	base       logicState
	blockStart int
	blockEnd   int
}

const uniquenessBlock = 12

// newUniquenessChecker takes the solution, which must be the only one of
// the full grid of clues the removals start from.
func newUniquenessChecker(solution grid, maxValue int, order []point) *uniquenessChecker {
	width, height := len(solution[0]), len(solution)
	flat := make([]int, 0, width*height)
	for _, row := range solution {
		flat = append(flat, row...)
	}
	return &uniquenessChecker{s: newLogicBoard(width, height), maxValue: maxValue, order: order, solution: flat}
}

// check reports whether the k-th cell of the order can be removed from
// givens with the solution staying unique. Calls must come in order of k,
// and givens may change only at cells of the order already checked.
func (u *uniquenessChecker) check(givens grid, k, budget int) bool {
	s := u.s
	if k >= u.blockEnd {
		u.blockStart, u.blockEnd = k, min(k+uniquenessBlock, len(u.order))
		saved := make([]int, 0, uniquenessBlock)
		for _, p := range u.order[k:u.blockEnd] {
			saved = append(saved, givens[p.y][p.x])
			givens[p.y][p.x] = 0
		}
		u.base = s.load(givens, u.maxValue)
		for j, p := range u.order[k:u.blockEnd] {
			givens[p.y][p.x] = saved[j]
		}
		s.stale = true
		if !s.settle(u.base, techContradiction) {
			// Blanking clues can't make a solvable puzzle contradictory,
			// but fall back to a fresh check if it ever does.
			u.blockEnd = 0
			p := u.order[k]
			return s.keepsUnique(givens, u.maxValue, p, givens[p.y][p.x], budget)
		}
	}
	cell := u.order[k]
	st := logicState{val: slices.Clone(u.base.val), cand: slices.Clone(u.base.cand)}
	s.beginDirty()
	for _, p := range u.order[u.blockStart:u.blockEnd] {
		v := givens[p.y][p.x]
		i := p.y*s.w + p.x
		if p == cell || v == 0 || st.val[i] == v {
			continue
		}
		if st.cand[i]&(1<<v) == 0 {
			// The fixed point already rules out a standing clue: only
			// possible if the givens have no solution.
			return false
		}
		s.markCell(i, st.cand[i])
		st.val[i] = v
		st.cand[i] = 1 << v
	}
	return s.keepsUniqueFrom(st, cell.y*s.w+cell.x, givens[cell.y][cell.x], budget, u.solution)
}

// count counts solutions up to limit, spending one unit of budget per
// node. st must be at a fixed point apart from the changes recorded since
// beginDirty.
func (s *logicSolver) count(st logicState, limit int, budget *int) int {
	*budget--
	if *budget < 0 {
		return limit
	}
	s.stale = true
	if !s.settleDirty(st, techContradiction) {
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
		s.beginDirty()
		s.markCell(cell, st.cand[cell])
		total += s.count(child, limit-total, budget)
		if total >= limit {
			return total
		}
	}
	return total
}
