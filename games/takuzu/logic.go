package takuzu

import (
	"math/bits"
	"slices"
)

type technique int

const (
	techRelation technique = iota
	techPair
	techSandwich
	techBalance
	techLineAnalysis
	techDuplicate
	techContradiction
	techCount
)

var techniqueNames = [techCount]string{
	techRelation:      "relation",
	techPair:          "pair",
	techSandwich:      "sandwich",
	techBalance:       "balance",
	techLineAnalysis:  "line_analysis",
	techDuplicate:     "duplicate",
	techContradiction: "contradiction",
}

type logicGrade struct {
	Solved  bool
	Hardest technique
	Uses    [techCount]int
}

func (s *lineSolver) gradeLogic(g grid) logicGrade {
	grade := logicGrade{Hardest: -1}
	st, ok := s.stateFromGrid(g)
	if !ok {
		return grade
	}
	for !s.solved(&st) {
		progressed := false
		for t := range techCount {
			if n := s.applyTechnique(&st, t); n > 0 {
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
	grade.Solved = true
	return grade
}

func (s *lineSolver) solved(st *solverState) bool {
	for y := range s.size {
		if st.rowOne[y]|st.rowZero[y] != s.full {
			return false
		}
	}
	return true
}

func (s *lineSolver) applyTechnique(st *solverState, t technique) int {
	if t == techContradiction {
		return s.applyContradiction(st)
	}
	filled := 0
	for _, row := range [2]bool{true, false} {
		for i := range s.size {
			one, zero := st.colOne[i], st.colZero[i]
			if row {
				one, zero = st.rowOne[i], st.rowZero[i]
			}
			if one|zero == s.full {
				continue
			}
			forcedOne, forcedZero := s.deduce(st, t, row, i, one, zero)
			filled += bits.OnesCount16(forcedOne) + bits.OnesCount16(forcedZero)
			s.fill(st, row, i, forcedOne, forcedZero)
		}
	}
	return filled
}

func (s *lineSolver) deduce(st *solverState, t technique, row bool, i int, one, zero uint16) (uint16, uint16) {
	unknown := s.full &^ (one | zero)
	same, diff := s.colSame[i], s.colDiff[i]
	if row {
		same, diff = s.rowSame[i], s.rowDiff[i]
	}
	switch t {
	case techRelation:
		toOne, toZero := relationForced(same, diff, one, zero)
		return toOne & unknown, toZero & unknown
	case techPair:
		return pairEnds(zero) & unknown, pairEnds(one) & unknown
	case techSandwich:
		return sandwiched(zero) & unknown, sandwiched(one) & unknown
	case techBalance:
		half := s.size / 2
		if bits.OnesCount16(one) == half {
			return 0, unknown
		}
		if bits.OnesCount16(zero) == half {
			return unknown, 0
		}
	case techLineAnalysis:
		info := s.info(one, zero, same, diff)
		return info.forcedOne, info.forcedZero
	case techDuplicate:
		return s.forcedAvoiding(st, row, one, zero, same, diff)
	}
	return 0, 0
}

func relationForced(same, diff, one, zero uint16) (toOne, toZero uint16) {
	toOne = same&(one>>1) | diff&(zero>>1) | (same&one|diff&zero)<<1
	toZero = same&(zero>>1) | diff&(one>>1) | (same&zero|diff&one)<<1
	return toOne, toZero
}

func pairEnds(m uint16) uint16 {
	pairs := m & (m >> 1)
	return pairs>>1 | pairs<<2
}

func sandwiched(m uint16) uint16 {
	return (m & (m >> 2)) << 1
}

func (s *lineSolver) forcedAvoiding(st *solverState, row bool, one, zero, same, diff uint16) (uint16, uint16) {
	done, doneZero := &st.colOne, &st.colZero
	if row {
		done, doneZero = &st.rowOne, &st.rowZero
	}
	var match [maxLineWords]uint64
	if s.lines.match(&match, one, zero, same, diff) == 0 {
		return 0, 0
	}
	m := match[:s.lines.words]
	for j := range s.size {
		if done[j]|doneZero[j] == s.full {
			if k, ok := slices.BinarySearch(s.lines.patterns, done[j]); ok {
				m[k/64] &^= 1 << (k % 64)
			}
		}
	}
	if !slices.ContainsFunc(m, func(w uint64) bool { return w != 0 }) {
		return 0, 0
	}
	return s.lines.forced(m, s.full&^(one|zero))
}

func (s *lineSolver) fill(st *solverState, row bool, i int, forcedOne, forcedZero uint16) {
	for m := forcedOne; m != 0; m &= m - 1 {
		j := bits.TrailingZeros16(m)
		x, y := j, i
		if !row {
			x, y = i, j
		}
		st.rowOne[y] |= 1 << x
		st.colOne[x] |= 1 << y
		st.dirtyRows |= 1 << y
		st.dirtyCols |= 1 << x
	}
	for m := forcedZero; m != 0; m &= m - 1 {
		j := bits.TrailingZeros16(m)
		x, y := j, i
		if !row {
			x, y = i, j
		}
		st.rowZero[y] |= 1 << x
		st.colZero[x] |= 1 << y
		st.dirtyRows |= 1 << y
		st.dirtyCols |= 1 << x
	}
}

func (s *lineSolver) applyContradiction(st *solverState) int {
	for y := range s.size {
		for m := s.full &^ (st.rowOne[y] | st.rowZero[y]); m != 0; m &= m - 1 {
			x := bits.TrailingZeros16(m)
			for _, one := range [2]bool{true, false} {
				trial := *st
				s.fill(&trial, true, y, boolMask(one, 1<<x), boolMask(!one, 1<<x))
				if s.propagate(&trial) {
					continue
				}
				s.fill(st, true, y, boolMask(!one, 1<<x), boolMask(one, 1<<x))
				return 1
			}
		}
	}
	return 0
}
