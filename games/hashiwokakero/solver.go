package hashiwokakero

import "slices"

// hashiEdge is a possible bridge between two islands that see each other.
type hashiEdge struct {
	a, b  int // island slice indices
	cross []int
}

// hashiSolver counts solutions with interval propagation over bridge counts:
// each edge keeps a [lo, hi] range within 0..2, each island's remaining
// requirement tightens its edges, a bridge that must exist closes every edge
// it crosses, and states whose possible bridges cannot connect all islands
// are pruned.
type hashiSolver struct {
	required []int
	edges    []hashiEdge
	incident [][]int  // island index -> edge indices
	found    [][]int8 // bridge counts of solutions found, when collecting
	collect  bool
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

// edgesCross reports whether a horizontal and a vertical bridge intersect
// strictly between their endpoints.
func edgesCross(islands []Island, e, f hashiEdge) bool {
	ea, eb, fa, fb := islands[e.a], islands[e.b], islands[f.a], islands[f.b]
	eh, fh := ea.Y == eb.Y, fa.Y == fb.Y
	if eh == fh {
		return false
	}
	if !eh {
		ea, eb, fa, fb = fa, fb, ea, eb
	}
	// ea-eb horizontal at row ea.Y; fa-fb vertical at column fa.X.
	minX, maxX := min(ea.X, eb.X), max(ea.X, eb.X)
	minY, maxY := min(fa.Y, fb.Y), max(fa.Y, fb.Y)
	return minX < fa.X && fa.X < maxX && minY < ea.Y && ea.Y < maxY
}

// countHashiSolutions returns the number of solutions, stopping at limit.
func countHashiSolutions(p Puzzle, limit int) int {
	if limit <= 0 || len(p.Islands) == 0 {
		return 0
	}
	return newHashiSolver(p).run(limit)
}

// solutions returns up to limit solutions as bridge counts per s.edges.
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
	st := hashiState{lo: make([]int8, len(s.edges)), hi: make([]int8, len(s.edges))}
	for i := range st.hi {
		st.hi[i] = 2
	}
	if !s.propagate(st) {
		return 0
	}
	return s.count(st, limit)
}

func (s *hashiSolver) propagate(st hashiState) bool {
	for changed := true; changed; {
		changed = false
		for i, req := range s.required {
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
				if lo != int(st.lo[e]) || hi != int(st.hi[e]) {
					st.lo[e], st.hi[e] = int8(lo), int8(hi)
					changed = true
				}
			}
		}
		for e, edge := range s.edges {
			if st.lo[e] == 0 {
				continue
			}
			for _, f := range edge.cross {
				if st.lo[f] > 0 {
					return false
				}
				if st.hi[f] > 0 {
					st.hi[f] = 0
					changed = true
				}
			}
		}
	}
	return s.canConnect(st)
}

// canConnect reports whether the edges that may still carry a bridge
// connect every island.
func (s *hashiSolver) canConnect(st hashiState) bool {
	n := len(s.required)
	seen := make([]bool, n)
	stack := []int{0}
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
	branch := -1
	for e := range s.edges {
		if st.lo[e] != st.hi[e] && (branch < 0 || st.hi[e]-st.lo[e] < st.hi[branch]-st.lo[branch]) {
			branch = e
		}
	}
	if branch < 0 {
		// Every edge is fixed: island sums and crossings hold by propagation,
		// so only the fixed bridges themselves must connect the islands.
		if s.collect {
			s.found = append(s.found, slices.Clone(st.lo))
		}
		return 1
	}
	total := 0
	for v := st.lo[branch]; v <= st.hi[branch]; v++ {
		next := hashiState{lo: slices.Clone(st.lo), hi: slices.Clone(st.hi)}
		next.lo[branch], next.hi[branch] = v, v
		if !s.propagate(next) {
			continue
		}
		total += s.count(next, limit-total)
		if total >= limit {
			return total
		}
	}
	return total
}
