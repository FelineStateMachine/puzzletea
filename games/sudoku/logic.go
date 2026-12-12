package sudoku

import "math/bits"

type technique int

const (
	techHiddenSingle technique = iota
	techNakedSingle
	techLockedCandidates
	techNakedPair
	techHiddenPair
	techNakedTriple
	techHiddenTriple
	techXWing
	techCount
)

var techniqueNames = [techCount]string{
	techHiddenSingle:     "hidden_single",
	techNakedSingle:      "naked_single",
	techLockedCandidates: "locked_candidates",
	techNakedPair:        "naked_pair",
	techHiddenPair:       "hidden_pair",
	techNakedTriple:      "naked_triple",
	techHiddenTriple:     "hidden_triple",
	techXWing:            "x_wing",
}

const cellCount = gridSize * gridSize

var units = buildUnits()

var cellUnits = buildCellUnits()

var peers = buildPeers()

func buildUnits() [27][gridSize]int {
	var u [27][gridSize]int
	for i := range gridSize {
		for j := range gridSize {
			u[i][j] = i*gridSize + j
			u[gridSize+i][j] = j*gridSize + i
			u[2*gridSize+i][j] = ((i/3)*3+j/3)*gridSize + (i%3)*3 + j%3
		}
	}
	return u
}

func buildCellUnits() [cellCount][3]int {
	var cu [cellCount][3]int
	for c := range cellCount {
		x, y := c%gridSize, c/gridSize
		cu[c] = [3]int{y, gridSize + x, 2*gridSize + boxIndex(x, y)}
	}
	return cu
}

func buildPeers() [cellCount][20]int {
	var p [cellCount][20]int
	for c := range cellCount {
		seen := map[int]bool{c: true}
		n := 0
		for _, u := range cellUnits[c] {
			for _, o := range units[u] {
				if !seen[o] {
					seen[o] = true
					p[c][n] = o
					n++
				}
			}
		}
	}
	return p
}

type logicGrade struct {
	Solved  bool
	Hardest technique
	Steps   int
	Uses    [techCount]int
	// SingleShare sums, over the first optionSteps steps, the share of open
	// cells a single could fill at that point. It follows Pelánek's
	// "dependency" metric: fewer ways forward make a puzzle harder. The share
	// keeps nearly full grids from counting as hard for having few open cells.
	SingleShare float64
	OptionSteps int
}

// optionSteps is how many opening steps count toward SingleOptions. Pelánek
// averages over the first 20 to 30.
const optionSteps = 25

type logicState struct {
	value [cellCount]int
	cand  [cellCount]uint16
	open  int
}

func newLogicState(g *grid) (logicState, bool) {
	var s logicState
	for c := range cellCount {
		s.cand[c] = allDigitsMask
	}
	s.open = cellCount
	for y := range gridSize {
		for x := range gridSize {
			if v := g[y][x].v; v != 0 {
				if !s.assign(y*gridSize+x, v) {
					return s, false
				}
			}
		}
	}
	return s, true
}

func (s *logicState) assign(c, v int) bool {
	bit := valueBit(v)
	if s.value[c] != 0 || s.cand[c]&bit == 0 {
		return false
	}
	s.value[c] = v
	s.cand[c] = 0
	s.open--
	for _, p := range peers[c] {
		s.cand[p] &^= bit
	}
	return true
}

func (s *logicState) eliminate(c int, mask uint16) bool {
	if s.cand[c]&mask == 0 {
		return false
	}
	s.cand[c] &^= mask
	return true
}

func gradeLogic(g *grid) logicGrade {
	return gradeLogicUpTo(g, techCount-1)
}

func gradeLogicUpTo(g *grid, limit technique) logicGrade {
	grade, _ := solveLogic(g, limit)
	return grade
}

func solveLogic(g *grid, limit technique) (logicGrade, logicState) {
	grade := logicGrade{Hardest: -1}
	s, ok := newLogicState(g)
	if !ok {
		return grade, s
	}
	steps := [techCount]func(*logicState) bool{
		techHiddenSingle:     (*logicState).hiddenSingle,
		techNakedSingle:      (*logicState).nakedSingle,
		techLockedCandidates: (*logicState).lockedCandidates,
		techNakedPair:        func(s *logicState) bool { return s.nakedSubset(2) },
		techHiddenPair:       func(s *logicState) bool { return s.hiddenSubset(2) },
		techNakedTriple:      func(s *logicState) bool { return s.nakedSubset(3) },
		techHiddenTriple:     func(s *logicState) bool { return s.hiddenSubset(3) },
		techXWing:            (*logicState).xWing,
	}
	for s.open > 0 {
		if s.contradiction() {
			return grade, s
		}
		if grade.OptionSteps < optionSteps {
			grade.SingleShare += float64(s.singleOptions()) / float64(s.open)
			grade.OptionSteps++
		}
		progressed := false
		for t, step := range steps[:limit+1] {
			if step(&s) {
				grade.Uses[t]++
				grade.Steps++
				if technique(t) > grade.Hardest {
					grade.Hardest = technique(t)
				}
				progressed = true
				break
			}
		}
		if !progressed {
			return grade, s
		}
	}
	grade.Solved = true
	return grade, s
}

// singleOptions counts the open cells that a naked or hidden single could
// fill right now.
func (s *logicState) singleOptions() int {
	var ready [cellCount]bool
	n := 0
	for c := range cellCount {
		if s.value[c] == 0 && bits.OnesCount16(s.cand[c]) == 1 {
			ready[c] = true
			n++
		}
	}
	for _, unit := range units {
		once := s.uniqueCandidates(unit)
		if once == 0 {
			continue
		}
		for _, c := range unit {
			if s.cand[c]&once != 0 && !ready[c] {
				ready[c] = true
				n++
			}
		}
	}
	return n
}

func (s *logicState) contradiction() bool {
	for c := range cellCount {
		if s.value[c] == 0 && s.cand[c] == 0 {
			return true
		}
	}
	return false
}

func (s *logicState) hiddenSingle() bool {
	for _, unit := range units {
		once := s.uniqueCandidates(unit)
		if once == 0 {
			continue
		}
		v := bits.TrailingZeros16(once)
		bit := valueBit(v)
		for _, c := range unit {
			if s.cand[c]&bit != 0 {
				return s.assign(c, v)
			}
		}
	}
	return false
}

// uniqueCandidates is the set of values that only one cell of unit can take.
func (s *logicState) uniqueCandidates(unit [gridSize]int) uint16 {
	var seen, twice uint16
	for _, c := range unit {
		m := s.cand[c]
		twice |= seen & m
		seen |= m
	}
	return seen &^ twice
}

func (s *logicState) nakedSingle() bool {
	for c := range cellCount {
		if s.value[c] == 0 && bits.OnesCount16(s.cand[c]) == 1 {
			return s.assign(c, bits.TrailingZeros16(s.cand[c]))
		}
	}
	return false
}

func (s *logicState) lockedCandidates() bool {
	for a := range units {
		for v := 1; v <= gridSize; v++ {
			bit := valueBit(v)
			var buf [gridSize]int
			where := buf[:0]
			for _, c := range units[a] {
				if s.cand[c]&bit != 0 {
					where = append(where, c)
				}
			}
			if len(where) < 2 {
				continue
			}
			for _, b := range cellUnits[where[0]] {
				if b == a || !allInUnit(where, b) {
					continue
				}
				changed := false
				for _, c := range units[b] {
					if !inUnit(c, a) {
						changed = s.eliminate(c, bit) || changed
					}
				}
				if changed {
					return true
				}
			}
		}
	}
	return false
}

func inUnit(c, u int) bool {
	cu := cellUnits[c]
	return cu[0] == u || cu[1] == u || cu[2] == u
}

func allInUnit(cells []int, u int) bool {
	for _, c := range cells {
		if !inUnit(c, u) {
			return false
		}
	}
	return true
}

func (s *logicState) nakedSubset(size int) bool {
	for _, unit := range units {
		var buf [gridSize]int
		open := buf[:0]
		for _, c := range unit {
			if n := bits.OnesCount16(s.cand[c]); n >= 2 && n <= size {
				open = append(open, c)
			}
		}
		found := false
		forEachCombination(len(open), size, func(idx []int) bool {
			var union uint16
			for _, i := range idx {
				union |= s.cand[open[i]]
			}
			if bits.OnesCount16(union) != size {
				return false
			}
			for _, c := range unit {
				if s.value[c] != 0 || containsCell(open, idx, c) {
					continue
				}
				found = s.eliminate(c, union) || found
			}
			return found
		})
		if found {
			return true
		}
	}
	return false
}

func containsCell(open, idx []int, c int) bool {
	for _, i := range idx {
		if open[i] == c {
			return true
		}
	}
	return false
}

func (s *logicState) hiddenSubset(size int) bool {
	for _, unit := range units {
		var buf [gridSize]int
		digits := buf[:0]
		var spots [gridSize + 1]uint16
		for v := 1; v <= gridSize; v++ {
			bit := valueBit(v)
			for i, c := range unit {
				if s.cand[c]&bit != 0 {
					spots[v] |= 1 << i
				}
			}
			if n := bits.OnesCount16(spots[v]); n >= 2 && n <= size {
				digits = append(digits, v)
			}
		}
		found := false
		forEachCombination(len(digits), size, func(idx []int) bool {
			var where, keep uint16
			for _, i := range idx {
				where |= spots[digits[i]]
				keep |= valueBit(digits[i])
			}
			if bits.OnesCount16(where) != size {
				return false
			}
			for i, c := range unit {
				if where&(1<<i) != 0 {
					found = s.eliminate(c, allDigitsMask&^keep) || found
				}
			}
			return found
		})
		if found {
			return true
		}
	}
	return false
}

func (s *logicState) xWing() bool {
	for _, base := range [2]int{0, gridSize} {
		cover := gridSize - base
		for v := 1; v <= gridSize; v++ {
			bit := valueBit(v)
			var pos [gridSize]uint16
			for i := range gridSize {
				for j, c := range units[base+i] {
					if s.cand[c]&bit != 0 {
						pos[i] |= 1 << j
					}
				}
			}
			for a := range gridSize {
				if bits.OnesCount16(pos[a]) != 2 {
					continue
				}
				for b := a + 1; b < gridSize; b++ {
					if pos[b] != pos[a] {
						continue
					}
					changed := false
					for j := range gridSize {
						if pos[a]&(1<<j) == 0 {
							continue
						}
						for i, c := range units[cover+j] {
							if i != a && i != b {
								changed = s.eliminate(c, bit) || changed
							}
						}
					}
					if changed {
						return true
					}
				}
			}
		}
	}
	return false
}

func forEachCombination(n, size int, fn func([]int) bool) {
	if size > n {
		return
	}
	var buf [gridSize]int
	idx := buf[:size]
	for i := range idx {
		idx[i] = i
	}
	for {
		if fn(idx) {
			return
		}
		i := size - 1
		for i >= 0 && idx[i] == n-size+i {
			i--
		}
		if i < 0 {
			return
		}
		idx[i]++
		for j := i + 1; j < size; j++ {
			idx[j] = idx[j-1] + 1
		}
	}
}
