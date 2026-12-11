package takuzu

import "math/bits"

// technique is a human Takuzu deduction, ordered from easiest to hardest.
type technique int

const (
	// techRelation fills a cell from a known neighbor across an equal or
	// different sign. Plain Takuzu has no signs, so it never applies there.
	techRelation technique = iota
	// techPair fills both ends of two equal neighbors with the other value.
	techPair
	// techSandwich fills the gap between two equal cells one apart.
	techSandwich
	// techBalance fills a line that already holds half of one value.
	techBalance
	// techLineAnalysis finds cells that every balanced, triple-free
	// completion of a line agrees on, such as the last free value that
	// would otherwise force three in a row.
	techLineAnalysis
	// techDuplicate rules out completions that would copy a finished line.
	techDuplicate
	// techContradiction fills a cell whose other value leads, through line
	// analysis alone, to a line with no valid completion.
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

// logicGrade records how a technique solver, which always applies the
// easiest technique that makes progress, gets through a puzzle.
type logicGrade struct {
	Solved  bool
	Hardest technique // -1 when the puzzle has no empty cells
	Uses    [techCount]int
}

// gradeLogic solves g with human techniques only, never guessing. Each use
// counts the cells one technique filled in one pass over the grid.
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

// applyTechnique fills every cell t deduces from the current state, line by
// line, and returns how many it filled. A contradiction fills one cell at a
// time, since each is a separate chain of reasoning.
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

// deduce returns the unknown cells of one line that t forces to 1 and to 0.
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

// relationForced returns the cells a sign forces from a known neighbor. Bit
// i of same or diff links cells i and i+1.
func relationForced(same, diff, one, zero uint16) (toOne, toZero uint16) {
	toOne = same&(one>>1) | diff&(zero>>1) | (same&one|diff&zero)<<1
	toZero = same&(zero>>1) | diff&(one>>1) | (same&zero|diff&one)<<1
	return toOne, toZero
}

// pairEnds marks the cells on both ends of two equal neighbors in m.
func pairEnds(m uint16) uint16 {
	pairs := m & (m >> 1)
	return pairs>>1 | pairs<<2
}

// sandwiched marks the cells between two set cells of m one apart.
func sandwiched(m uint16) uint16 {
	return (m & (m >> 2)) << 1
}

// forcedAvoiding intersects the valid completions of a line that keep its
// signs and differ from every finished line in the same direction.
func (s *lineSolver) forcedAvoiding(st *solverState, row bool, one, zero, same, diff uint16) (uint16, uint16) {
	done, doneZero := &st.colOne, &st.colZero
	if row {
		done, doneZero = &st.rowOne, &st.rowZero
	}
	and, or := s.full, uint16(0)
	count := 0
next:
	for _, p := range s.patterns {
		if p&one != one || p&zero != 0 {
			continue
		}
		if changes := p ^ p>>1; changes&same != 0 || ^changes&diff != 0 {
			continue
		}
		for j := range s.size {
			if done[j]|doneZero[j] == s.full && done[j] == p {
				continue next
			}
		}
		and &= p
		or |= p
		count++
	}
	if count == 0 {
		return 0, 0
	}
	known := one | zero
	return and &^ known, s.full &^ or &^ known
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
	}
	for m := forcedZero; m != 0; m &= m - 1 {
		j := bits.TrailingZeros16(m)
		x, y := j, i
		if !row {
			x, y = i, j
		}
		st.rowZero[y] |= 1 << x
		st.colZero[x] |= 1 << y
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
