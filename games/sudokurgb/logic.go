package sudokurgb

import "math/bits"

// technique is a human Sudoku RGB deduction, ordered from easiest to
// hardest. Grading applies the easiest technique that makes progress, the
// constrained-solver model from Pelánek, "Difficulty Rating of Sudoku
// Puzzles: An Overview and Evaluation" (2014), adapted to houses that hold
// three of each value.
type technique int

const (
	// techSingle fills a cell that only one value still fits.
	techSingle technique = iota
	// techQuotaFill fills every cell of a house that can take a value when
	// the house needs exactly that many more of it.
	techQuotaFill
	// techQuotaLock removes a value from a line outside a box, or from a box
	// outside a line, when the overlap must already hold all the line's or
	// box's remaining copies of it.
	techQuotaLock
	// techContradiction removes a value from a cell when placing it leads,
	// through the easier techniques, to a cell or house that cannot be
	// completed.
	techContradiction
	techCount
)

var techniqueNames = [techCount]string{
	techSingle:        "single",
	techQuotaFill:     "quota_fill",
	techQuotaLock:     "quota_lock",
	techContradiction: "contradiction",
}

const (
	cellCount  = gridSize * gridSize
	houseCount = 3 * gridSize
)

// houses lists the rows, columns and boxes as cell indices (y*9+x): rows
// first, then columns, then boxes.
var houses = buildHouses()

// cellHouses maps each cell to its row, column and box.
var cellHouses = buildCellHouses()

func buildHouses() [houseCount][gridSize]int {
	var h [houseCount][gridSize]int
	for i := range gridSize {
		for j := range gridSize {
			h[i][j] = i*gridSize + j
			h[gridSize+i][j] = j*gridSize + i
			h[2*gridSize+i][j] = ((i/3)*3+j/3)*gridSize + (i%3)*3 + j%3
		}
	}
	return h
}

func buildCellHouses() [cellCount][3]int {
	var ch [cellCount][3]int
	for c := range cellCount {
		x, y := c%gridSize, c/gridSize
		ch[c] = [3]int{y, gridSize + x, 2*gridSize + boxIndex(x, y)}
	}
	return ch
}

type logicGrade struct {
	Solved  bool
	Hardest technique // -1 when no technique was needed
	Uses    [techCount]int
}

// logicState tracks each open cell's candidates as a bitmask over values
// 1..3 and how many more of each value each house needs.
type logicState struct {
	value [cellCount]int
	cand  [cellCount]uint8
	need  [houseCount][valueCount + 1]int
	open  int
}

func newLogicState(g *grid) (logicState, bool) {
	var s logicState
	for c := range cellCount {
		s.cand[c] = allValuesMask
	}
	for h := range houseCount {
		for v := 1; v <= valueCount; v++ {
			s.need[h][v] = houseQuota
		}
	}
	s.open = cellCount
	for y := range gridSize {
		for x := range gridSize {
			if v := g[y][x].v; v != 0 {
				c := y*gridSize + x
				if s.cand[c]&(1<<v) == 0 {
					return s, false
				}
				s.assign(c, v)
			}
		}
	}
	return s, true
}

// assign places v in cell c and removes v from the other cells of any house
// that no longer needs it.
func (s *logicState) assign(c, v int) {
	s.value[c] = v
	s.cand[c] = 0
	s.open--
	for _, h := range cellHouses[c] {
		s.need[h][v]--
		if s.need[h][v] > 0 {
			continue
		}
		for _, o := range houses[h] {
			s.cand[o] &^= 1 << v
		}
	}
}

// consistent reports whether every open cell has a candidate and every house
// has room for the copies it still needs.
func (s *logicState) consistent() bool {
	for c := range cellCount {
		if s.value[c] == 0 && s.cand[c] == 0 {
			return false
		}
	}
	for h := range houseCount {
		for v := 1; v <= valueCount; v++ {
			if s.need[h][v] > s.room(h, v) {
				return false
			}
		}
	}
	return true
}

// room counts the open cells of house h that can still take v.
func (s *logicState) room(h, v int) int {
	n := 0
	for _, c := range houses[h] {
		if s.cand[c]&(1<<v) != 0 {
			n++
		}
	}
	return n
}

// gradeLogic solves g with human techniques only and reports which it
// needed. Each use counts one cell filled or one candidate removed.
func gradeLogic(g *grid) logicGrade {
	grade := logicGrade{Hardest: -1}
	s, ok := newLogicState(g)
	if !ok {
		return grade
	}
	for s.open > 0 {
		if !s.consistent() {
			return grade
		}
		progressed := false
		for t := range techCount {
			if n := s.apply(t); n > 0 {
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

// apply runs technique t once over the grid and returns how many cells it
// filled or candidates it removed.
func (s *logicState) apply(t technique) int {
	switch t {
	case techSingle:
		return s.applySingles()
	case techQuotaFill:
		return s.applyQuotaFill()
	case techQuotaLock:
		return s.applyQuotaLock()
	case techContradiction:
		return s.applyContradiction()
	}
	return 0
}

func (s *logicState) applySingles() int {
	n := 0
	for c := range cellCount {
		if s.value[c] == 0 && bits.OnesCount8(s.cand[c]) == 1 {
			s.assign(c, bits.TrailingZeros8(s.cand[c]))
			n++
		}
	}
	return n
}

func (s *logicState) applyQuotaFill() int {
	n := 0
	for h := range houseCount {
		for v := 1; v <= valueCount; v++ {
			need := s.need[h][v]
			if need == 0 || s.room(h, v) != need {
				continue
			}
			for _, c := range houses[h] {
				if s.cand[c]&(1<<v) != 0 {
					s.assign(c, v)
					n++
				}
			}
		}
	}
	return n
}

// applyQuotaLock checks each box against each row and column through it.
// If the box can fit at most k copies of v outside the line, at least
// need-k of its copies sit in the overlap; when that covers everything the
// line still needs, the rest of the line cannot take v. The same holds with
// box and line swapped.
func (s *logicState) applyQuotaLock() int {
	n := 0
	for b := range gridSize {
		box := 2*gridSize + b
		for i := range 3 {
			row := (b/3)*3 + i
			col := gridSize + (b%3)*3 + i
			for _, line := range [2]int{row, col} {
				for v := 1; v <= valueCount; v++ {
					n += s.lock(box, line, v)
					n += s.lock(line, box, v)
				}
			}
		}
	}
	return n
}

// lock removes v from cells of target outside source when source's copies
// of v that must fall in the overlap cover all that target still needs.
func (s *logicState) lock(source, target, v int) int {
	need := s.need[target][v]
	if need == 0 {
		return 0
	}
	outside := 0
	for _, c := range houses[source] {
		if s.cand[c]&(1<<v) != 0 && !inHouse(c, target) {
			outside++
		}
	}
	if s.need[source][v]-outside < need {
		return 0
	}
	n := 0
	for _, c := range houses[target] {
		if s.cand[c]&(1<<v) != 0 && !inHouse(c, source) {
			s.cand[c] &^= 1 << v
			n++
		}
	}
	return n
}

func inHouse(c, h int) bool {
	for _, ch := range cellHouses[c] {
		if ch == h {
			return true
		}
	}
	return false
}

// applyContradiction removes the first candidate whose placement makes the
// easier techniques reach an impossible state.
func (s *logicState) applyContradiction() int {
	for c := range cellCount {
		if s.value[c] != 0 || bits.OnesCount8(s.cand[c]) < 2 {
			continue
		}
		for v := 1; v <= valueCount; v++ {
			if s.cand[c]&(1<<v) == 0 {
				continue
			}
			trial := *s
			trial.assign(c, v)
			if trial.propagate() {
				continue
			}
			s.cand[c] &^= 1 << v
			return 1
		}
	}
	return 0
}

// propagate applies the techniques easier than contradiction until none
// makes progress, and reports false if the state becomes impossible.
func (s *logicState) propagate() bool {
	for s.open > 0 {
		if !s.consistent() {
			return false
		}
		progressed := false
		for t := range techContradiction {
			if s.apply(t) > 0 {
				progressed = true
				break
			}
		}
		if !progressed {
			return true
		}
	}
	return s.consistent()
}
