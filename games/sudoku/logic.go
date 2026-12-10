package sudoku

import "math/bits"

// technique is a human solving technique, ordered from easiest to hardest.
//
// The ordering and the "apply the simplest technique that makes progress"
// loop follow the constrained-solver model in Pelánek, "Difficulty Rating of
// Sudoku Puzzles: An Overview and Evaluation" (2014), which found that the
// techniques a human needs predict solve time far better than backtracking
// search effort.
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

// units lists the 27 rows, columns and boxes as cell indices (y*9+x).
var units = buildUnits()

// cellUnits maps each cell to its row, column and box unit indices.
var cellUnits = buildCellUnits()

// peers lists the 20 cells sharing a unit with each cell.
var peers = buildPeers()

func buildUnits() [27][gridSize]int {
	var u [27][gridSize]int
	for i := range gridSize {
		for j := range gridSize {
			u[i][j] = i*gridSize + j                                    // row i
			u[gridSize+i][j] = j*gridSize + i                           // column i
			u[2*gridSize+i][j] = ((i/3)*3+j/3)*gridSize + (i%3)*3 + j%3 // box i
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

// logicGrade summarizes how a human-style solver gets through a puzzle.
type logicGrade struct {
	Solved  bool
	Hardest technique // -1 when no technique was needed
	Steps   int
	Uses    [techCount]int
}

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

// eliminate removes mask from cell c and reports whether anything changed.
func (s *logicState) eliminate(c int, mask uint16) bool {
	if s.cand[c]&mask == 0 {
		return false
	}
	s.cand[c] &^= mask
	return true
}

// gradeLogic solves the puzzle by always applying the easiest technique that
// makes progress. A puzzle the techniques cannot finish reports Solved=false.
func gradeLogic(g *grid) logicGrade {
	return gradeLogicUpTo(g, techCount-1)
}

// gradeLogicUpTo is gradeLogic restricted to techniques no harder than limit.
func gradeLogicUpTo(g *grid, limit technique) logicGrade {
	grade, _ := solveLogic(g, limit)
	return grade
}

// solveLogic runs the technique solver and also returns its final state.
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
		for v := 1; v <= gridSize; v++ {
			bit := valueBit(v)
			at, n := -1, 0
			for _, c := range unit {
				if s.value[c] == v {
					n = -1
					break
				}
				if s.cand[c]&bit != 0 {
					at = c
					n++
				}
			}
			if n == 1 {
				return s.assign(at, v)
			}
		}
	}
	return false
}

func (s *logicState) nakedSingle() bool {
	for c := range cellCount {
		if s.value[c] == 0 && bits.OnesCount16(s.cand[c]) == 1 {
			return s.assign(c, bits.TrailingZeros16(s.cand[c]))
		}
	}
	return false
}

// lockedCandidates handles pointing (box -> line) and claiming (line -> box).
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

// nakedSubset finds size cells in a unit whose candidates union to size digits.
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

// hiddenSubset finds size digits confined to the same size cells of a unit.
func (s *logicState) hiddenSubset(size int) bool {
	for _, unit := range units {
		var buf [gridSize]int
		digits := buf[:0]
		var spots [gridSize + 1]uint16 // bit i set when unit[i] holds digit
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

// xWing looks for a digit confined to the same two columns in two rows (or the
// transpose) and clears it from the rest of those columns (rows).
func (s *logicState) xWing() bool {
	for _, base := range [2]int{0, gridSize} { // rows then columns
		cover := gridSize - base // the other orientation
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

// forEachCombination calls fn with each size-element index combination of
// 0..n-1 until fn returns true.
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
