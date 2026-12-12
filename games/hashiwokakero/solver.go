package hashiwokakero

import "slices"

type hashiEdge struct {
	a, b  int
	cross []int
}

type hashiSolver struct {
	required []int
	edges    []hashiEdge
	incident [][]int
	found    [][]int8
	collect  bool
	// maxNodes caps search nodes per run when positive; aborted reports
	// that a run hit the cap, so its count is not a proof.
	maxNodes int
	nodes    int
	aborted  bool

	// Scratch reused across calls: generation runs thousands of searches.
	queued []bool
	queue  []int
	seen   []bool
	stack  []int
	open   []int
	levels []hashiState
	depth  int
}

type hashiState struct {
	lo, hi []int8
}

func newHashiSolver(p Puzzle) *hashiSolver {
	index := make(map[int]int, len(p.Islands))
	s := &hashiSolver{
		required: make([]int, len(p.Islands)),
		incident: make([][]int, len(p.Islands)),
	}
	for i, isl := range p.Islands {
		index[isl.ID] = i
		s.required[i] = isl.Required
	}
	for _, pair := range connectableIslandPairs(&p) {
		e := len(s.edges)
		a, b := index[pair.id1], index[pair.id2]
		s.edges = append(s.edges, hashiEdge{a: a, b: b})
		s.incident[a] = append(s.incident[a], e)
		s.incident[b] = append(s.incident[b], e)
	}
	for i := range s.edges {
		for j := i + 1; j < len(s.edges); j++ {
			if edgesCross(p.Islands, s.edges[i], s.edges[j]) {
				s.edges[i].cross = append(s.edges[i].cross, j)
				s.edges[j].cross = append(s.edges[j].cross, i)
			}
		}
	}
	return s
}

func edgesCross(islands []Island, e, f hashiEdge) bool {
	ea, eb, fa, fb := islands[e.a], islands[e.b], islands[f.a], islands[f.b]
	eh, fh := ea.Y == eb.Y, fa.Y == fb.Y
	if eh == fh {
		return false
	}
	if !eh {
		ea, eb, fa, fb = fa, fb, ea, eb
	}
	minX, maxX := min(ea.X, eb.X), max(ea.X, eb.X)
	minY, maxY := min(fa.Y, fb.Y), max(fa.Y, fb.Y)
	return minX < fa.X && fa.X < maxX && minY < ea.Y && ea.Y < maxY
}

func countHashiSolutions(p Puzzle, limit int) int {
	if limit <= 0 || len(p.Islands) == 0 {
		return 0
	}
	return newHashiSolver(p).run(limit)
}

// generatorNodeLimit caps each solver run during generation. Typical runs
// need under a thousand nodes; the rare boards that blow past this budget
// took seconds each and are discarded instead of searched.
const generatorNodeLimit = 20000

// countHashiSolutionsBounded is countHashiSolutions under generatorNodeLimit.
// ok is false when the search gave up before proving the count.
func countHashiSolutionsBounded(p Puzzle, limit int) (count int, ok bool) {
	if limit <= 0 || len(p.Islands) == 0 {
		return 0, true
	}
	s := newHashiSolver(p)
	s.maxNodes = generatorNodeLimit
	count = s.run(limit)
	return count, !s.aborted
}

func (s *hashiSolver) solutions(limit int) [][]int8 {
	s.collect, s.found = true, nil
	s.run(limit)
	s.collect = false
	return s.found
}

func (s *hashiSolver) run(limit int) int {
	if limit <= 0 || len(s.required) == 0 {
		return 0
	}
	s.nodes, s.aborted = 0, false
	st := hashiState{lo: make([]int8, len(s.edges)), hi: make([]int8, len(s.edges))}
	for i := range st.hi {
		st.hi[i] = 2
	}
	if !s.propagate(st) {
		return 0
	}
	return s.count(st, limit)
}

func (s *hashiSolver) propagate(st hashiState, seeds ...int) bool {
	if len(s.queued) != len(s.required) {
		s.queued = make([]bool, len(s.required))
	}
	queued := s.queued
	clear(queued)
	queue := s.queue[:0]
	defer func() { s.queue = queue[:0] }()
	push := func(i int) {
		if !queued[i] {
			queued[i] = true
			queue = append(queue, i)
		}
	}
	block := func(e int) bool {
		for _, f := range s.edges[e].cross {
			if st.lo[f] > 0 {
				return false
			}
			if st.hi[f] > 0 {
				st.hi[f] = 0
				push(s.edges[f].a)
				push(s.edges[f].b)
			}
		}
		return true
	}
	if len(seeds) == 0 {
		for i := range s.required {
			push(i)
		}
	}
	for _, e := range seeds {
		if st.lo[e] > 0 && !block(e) {
			return false
		}
		push(s.edges[e].a)
		push(s.edges[e].b)
	}
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		queued[i] = false
		req := s.required[i]
		sumLo, sumHi := 0, 0
		for _, e := range s.incident[i] {
			sumLo += int(st.lo[e])
			sumHi += int(st.hi[e])
		}
		if sumLo > req || sumHi < req {
			return false
		}
		for _, e := range s.incident[i] {
			lo := max(int(st.lo[e]), req-(sumHi-int(st.hi[e])))
			hi := min(int(st.hi[e]), req-(sumLo-int(st.lo[e])))
			if lo > hi {
				return false
			}
			if lo == int(st.lo[e]) && hi == int(st.hi[e]) {
				continue
			}
			wasZero := st.lo[e] == 0
			sumLo += lo - int(st.lo[e])
			sumHi += hi - int(st.hi[e])
			st.lo[e], st.hi[e] = int8(lo), int8(hi)
			push(s.edges[e].a)
			push(s.edges[e].b)
			if wasZero && lo > 0 && !block(e) {
				return false
			}
		}
	}
	return s.canConnect(st)
}

func (s *hashiSolver) canConnect(st hashiState) bool {
	n := len(s.required)
	if len(s.seen) != n {
		s.seen = make([]bool, n)
	}
	seen := s.seen
	clear(seen)
	stack := append(s.stack[:0], 0)
	defer func() { s.stack = stack[:0] }()
	seen[0] = true
	reached := 1
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, e := range s.incident[i] {
			if st.hi[e] == 0 {
				continue
			}
			o := s.edges[e].a
			if o == i {
				o = s.edges[e].b
			}
			if !seen[o] {
				seen[o] = true
				reached++
				stack = append(stack, o)
			}
		}
	}
	return reached == n
}

func (s *hashiSolver) count(st hashiState, limit int) int {
	s.nodes++
	if s.maxNodes > 0 && s.nodes > s.maxNodes {
		s.aborted = true
		return limit
	}
	branch := s.pickBranch(st)
	if branch < 0 {
		if s.collect {
			s.found = append(s.found, slices.Clone(st.lo))
		}
		return 1
	}
	// Each depth reuses one state buffer for its children.
	if len(s.levels) <= s.depth {
		s.levels = append(s.levels, hashiState{lo: make([]int8, len(st.lo)), hi: make([]int8, len(st.hi))})
	}
	next := s.levels[s.depth]
	total := 0
	for v := st.lo[branch]; v <= st.hi[branch]; v++ {
		copy(next.lo, st.lo)
		copy(next.hi, st.hi)
		next.lo[branch], next.hi[branch] = v, v
		if !s.propagate(next, branch) {
			continue
		}
		s.depth++
		total += s.count(next, limit-total)
		s.depth--
		if total >= limit {
			return total
		}
	}
	return total
}

func (s *hashiSolver) pickBranch(st hashiState) int {
	if len(s.open) != len(s.required) {
		s.open = make([]int, len(s.required))
	}
	open := s.open
	clear(open)
	for e, edge := range s.edges {
		if st.lo[e] != st.hi[e] {
			open[edge.a]++
			open[edge.b]++
		}
	}
	branch, best := -1, 0
	for e, edge := range s.edges {
		if st.lo[e] == st.hi[e] {
			continue
		}
		score := min(open[edge.a], open[edge.b])*4 + int(st.hi[e]-st.lo[e])
		if branch < 0 || score < best {
			branch, best = e, score
		}
	}
	return branch
}
