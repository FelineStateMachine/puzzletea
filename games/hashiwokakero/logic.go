package hashiwokakero

import "slices"

type technique int

const (
	techComplete technique = iota
	techFull
	techLimit
	techIsolation
	techContradiction
	techCount
)

var techniqueNames = [techCount]string{
	techComplete:      "complete",
	techFull:          "full",
	techLimit:         "limit",
	techIsolation:     "isolation",
	techContradiction: "contradiction",
}

type logicGrade struct {
	Solved  bool
	Hardest technique
	Uses    [techCount]int
}

type logicSolver struct {
	*hashiSolver
	comp  []int
	stack []int
}

func gradeHashiLogic(p Puzzle) logicGrade {
	grade := logicGrade{Hardest: -1}
	if len(p.Islands) == 0 {
		return grade
	}
	s := &logicSolver{
		hashiSolver: newHashiSolver(p),
		comp:        make([]int, len(p.Islands)),
	}
	st := s.initial()
	for !s.solved(st) {
		progressed := false
		for t := range techCount {
			n, ok := s.apply(st, t, techCount)
			if !ok {
				return grade
			}
			if n > 0 {
				grade.Uses[t] += n
				grade.Hardest = max(grade.Hardest, t)
				progressed = true
				break
			}
		}
		if !progressed {
			return grade
		}
	}
	grade.Solved = s.valid(st)
	return grade
}

func (s *logicSolver) initial() hashiState {
	st := hashiState{lo: make([]int8, len(s.edges)), hi: make([]int8, len(s.edges))}
	for e := range st.hi {
		st.hi[e] = 2
	}
	return st
}

func (s *logicSolver) solved(st hashiState) bool {
	return slices.Equal(st.lo, st.hi)
}

func (s *logicSolver) apply(st hashiState, t, limit technique) (int, bool) {
	switch t {
	case techComplete:
		return s.complete(st)
	case techFull:
		return s.full(st)
	case techLimit:
		return s.limit(st)
	case techIsolation:
		return s.isolation(st), true
	default:
		return s.contradiction(st, limit)
	}
}

func (s *logicSolver) sums(st hashiState, i int) (int, int) {
	sumLo, sumHi := 0, 0
	for _, e := range s.incident[i] {
		sumLo += int(st.lo[e])
		sumHi += int(st.hi[e])
	}
	return sumLo, sumHi
}

func (s *logicSolver) complete(st hashiState) (int, bool) {
	n := 0
	for e, edge := range s.edges {
		if st.lo[e] == 0 {
			continue
		}
		for _, f := range edge.cross {
			if st.lo[f] > 0 {
				return n, false
			}
			if st.hi[f] > 0 {
				st.hi[f] = 0
				n++
			}
		}
	}
	for i, req := range s.required {
		sumLo, sumHi := s.sums(st, i)
		if sumLo > req || sumHi < req {
			return n, false
		}
		if sumLo != req {
			continue
		}
		for _, e := range s.incident[i] {
			if st.hi[e] != st.lo[e] {
				st.hi[e] = st.lo[e]
				n++
			}
		}
	}
	return n, true
}

func (s *logicSolver) full(st hashiState) (int, bool) {
	n := 0
	for i, req := range s.required {
		sumLo, sumHi := s.sums(st, i)
		if sumLo > req || sumHi < req {
			return n, false
		}
		if sumHi != req {
			continue
		}
		for _, e := range s.incident[i] {
			if st.lo[e] != st.hi[e] {
				st.lo[e] = st.hi[e]
				n++
			}
		}
	}
	return n, true
}

func (s *logicSolver) limit(st hashiState) (int, bool) {
	n := 0
	for i, req := range s.required {
		sumLo, sumHi := s.sums(st, i)
		if sumLo > req || sumHi < req {
			return n, false
		}
		for _, e := range s.incident[i] {
			lo := max(int(st.lo[e]), req-(sumHi-int(st.hi[e])))
			hi := min(int(st.hi[e]), req-(sumLo-int(st.lo[e])))
			if lo > hi {
				return n, false
			}
			if lo != int(st.lo[e]) || hi != int(st.hi[e]) {
				sumLo += lo - int(st.lo[e])
				sumHi += hi - int(st.hi[e])
				st.lo[e], st.hi[e] = int8(lo), int8(hi)
				n++
			}
		}
	}
	return n, true
}

func (s *logicSolver) isolation(st hashiState) int {
	n := 0
	for e, edge := range s.edges {
		if st.lo[e] == st.hi[e] {
			continue
		}
		old := st.lo[e]
		st.lo[e] = st.hi[e]
		closed := s.closedComponent(st, edge.a)
		st.lo[e] = old
		if closed {
			st.hi[e]--
			n++
		}
	}
	return n
}

func (s *logicSolver) closedComponent(st hashiState, start int) bool {
	for i := range s.comp {
		s.comp[i] = 0
	}
	s.stack = append(s.stack[:0], start)
	s.comp[start] = 1
	size := 1
	for len(s.stack) > 0 {
		i := s.stack[len(s.stack)-1]
		s.stack = s.stack[:len(s.stack)-1]
		sumLo := 0
		for _, e := range s.incident[i] {
			if st.lo[e] == 0 {
				continue
			}
			sumLo += int(st.lo[e])
			o := s.other(e, i)
			if s.comp[o] == 0 {
				s.comp[o] = 1
				size++
				s.stack = append(s.stack, o)
			}
		}
		if sumLo != s.required[i] {
			return false
		}
	}
	return size < len(s.required)
}

func (s *logicSolver) other(e, i int) int {
	if s.edges[e].a == i {
		return s.edges[e].b
	}
	return s.edges[e].a
}

func (s *logicSolver) contradiction(st hashiState, limit technique) (int, bool) {
	for e := range s.edges {
		if st.lo[e] == st.hi[e] {
			continue
		}
		if !s.survives(st, e, st.lo[e], limit) {
			st.lo[e]++
			return 1, true
		}
		if !s.survives(st, e, st.hi[e], limit) {
			st.hi[e]--
			return 1, true
		}
	}
	return 0, true
}

func (s *logicSolver) survives(st hashiState, e int, v int8, limit technique) bool {
	trial := hashiState{lo: slices.Clone(st.lo), hi: slices.Clone(st.hi)}
	trial.lo[e], trial.hi[e] = v, v
	for {
		progressed := false
		for t := range min(limit, techContradiction) {
			n, ok := s.apply(trial, t, limit)
			if !ok {
				return false
			}
			if n > 0 {
				progressed = true
				break
			}
		}
		if !progressed {
			return s.canConnect(trial)
		}
	}
}

func (s *logicSolver) valid(st hashiState) bool {
	for i, req := range s.required {
		if sumLo, _ := s.sums(st, i); sumLo != req {
			return false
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
		}
	}
	return s.canConnect(st)
}
