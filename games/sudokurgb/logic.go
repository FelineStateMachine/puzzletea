package sudokurgb

import "math/bits"

type technique int

const (
	techSingle technique = iota
	techQuotaFill
	techQuotaLock
	techContradiction
	techDeepContradiction
	techCount
)

var techniqueNames = [techCount]string{
	techSingle:            "single",
	techQuotaFill:         "quota_fill",
	techQuotaLock:         "quota_lock",
	techContradiction:     "contradiction",
	techDeepContradiction: "deep_contradiction",
}

const (
	cellCount  = gridSize * gridSize
	houseCount = 3 * gridSize
)

var houses = buildHouses()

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
	Hardest technique
	Uses    [techCount]int
	// SimpleShare sums, over the first optionSteps steps, the share of open
	// cells that a single or quota fill could settle at that point. It
	// follows Pelánek's "dependency" metric: fewer ways forward make a
	// puzzle harder.
	SimpleShare float64
	OptionSteps int
}

// optionSteps is how many opening steps count toward SimpleShare.
const optionSteps = 25

type logicState struct {
	value [cellCount]uint8
	cand  [cellCount]uint8
	need  [houseCount][valueCount + 1]int8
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

func (s *logicState) assign(c, v int) {
	s.value[c] = uint8(v)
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

func (s *logicState) consistent() bool {
	for c := range cellCount {
		if s.value[c] == 0 && s.cand[c] == 0 {
			return false
		}
	}
	for h := range houseCount {
		// Unrolled for the three values; this runs once per deduction step.
		var room [valueCount + 1]int8
		for _, c := range houses[h] {
			m := s.cand[c]
			room[1] += int8(m >> 1 & 1)
			room[2] += int8(m >> 2 & 1)
			room[3] += int8(m >> 3 & 1)
		}
		for v := 1; v <= valueCount; v++ {
			if s.need[h][v] > room[v] {
				return false
			}
		}
	}
	return true
}

func (s *logicState) room(h, v int) int {
	n := 0
	for _, c := range houses[h] {
		if s.cand[c]&(1<<v) != 0 {
			n++
		}
	}
	return n
}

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
		if grade.OptionSteps < optionSteps {
			grade.SimpleShare += s.simpleShare()
			grade.OptionSteps++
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

// simpleShare is the share of open cells that a single or a quota fill could
// settle right now.
func (s *logicState) simpleShare() float64 {
	if s.open == 0 {
		return 1
	}
	var ready [cellCount]bool
	n := 0
	for c := range cellCount {
		if s.value[c] == 0 && bits.OnesCount8(s.cand[c]) == 1 {
			ready[c] = true
			n++
		}
	}
	for h := range houseCount {
		for v := 1; v <= valueCount; v++ {
			need := int(s.need[h][v])
			if need == 0 || s.room(h, v) != need {
				continue
			}
			for _, c := range houses[h] {
				if s.cand[c]&(1<<v) != 0 && !ready[c] {
					ready[c] = true
					n++
				}
			}
		}
	}
	return float64(n) / float64(s.open)
}

func (s *logicState) apply(t technique) int {
	switch t {
	case techSingle:
		return s.applySingles()
	case techQuotaFill:
		return s.applyQuotaFill()
	case techQuotaLock:
		return s.applyQuotaLock()
	case techContradiction:
		return s.applyContradiction(techQuotaFill)
	case techDeepContradiction:
		return s.applyContradiction(techContradiction)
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
			need := int(s.need[h][v])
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

func (s *logicState) lock(source, target, v int) int {
	need := int(s.need[target][v])
	if need == 0 {
		return 0
	}
	outside := 0
	for _, c := range houses[source] {
		if s.cand[c]&(1<<v) != 0 && !inHouse(c, target) {
			outside++
		}
	}
	if int(s.need[source][v])-outside < need {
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

func (s *logicState) applyContradiction(depth technique) int {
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
			if trial.propagate(depth) {
				continue
			}
			s.cand[c] &^= 1 << v
			return 1
		}
	}
	return 0
}

func (s *logicState) propagate(depth technique) bool {
	for s.open > 0 {
		if !s.consistent() {
			return false
		}
		progressed := false
		for t := range depth {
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
