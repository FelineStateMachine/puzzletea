package nonogram

type technique int

const (
	techOverlap technique = iota
	techLine
	techProbe
	techCount
)

var techniqueNames = [techCount]string{
	techOverlap: "overlap",
	techLine:    "line",
	techProbe:   "probe",
}

type logicGrade struct {
	Solved  bool
	Hardest technique
	Rounds  int
	Uses    [techCount]int
	Lines   [techCount]int
	Cells   [techCount]int
}

type logicSolver struct {
	hints  Hints
	g      solutionGrid
	stack  undoStack
	rowBuf []cellState
	colBuf []cellState
}

func gradeLogic(hints Hints, w, h int) logicGrade {
	s := &logicSolver{
		hints:  hints,
		g:      newSolutionGrid(w, h),
		stack:  undoStack{changes: make([]cellChange, 0, w*h)},
		rowBuf: make([]cellState, w),
		colBuf: make([]cellState, h),
	}
	grade := logicGrade{Hardest: -1}
	for !s.g.isComplete() {
		progressed := false
		for t := range techCount {
			n, lines, ok := s.apply(t)
			if !ok {
				return logicGrade{Hardest: -1}
			}
			if n > 0 {
				grade.Uses[t]++
				grade.Lines[t] += lines
				grade.Cells[t] += n
				grade.Hardest = max(grade.Hardest, t)
				grade.Rounds++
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

func (s *logicSolver) apply(t technique) (cells, lines int, ok bool) {
	switch t {
	case techOverlap:
		return s.sweep(overlapLine)
	case techLine:
		return s.sweep(propagateLine)
	default:
		cells, ok = s.probe()
		return cells, cells, ok
	}
}

func (s *logicSolver) sweep(deduce func([]cellState, []int) ([]cellState, bool)) (cells, lines int, ok bool) {
	before := len(s.stack.changes)
	g := &s.g
	productive := func(start int) {
		if len(s.stack.changes) > start {
			lines++
		}
	}
	for y := range g.h {
		start := len(s.stack.changes)
		copy(s.rowBuf, g.cells[y])
		next, valid := deduce(s.rowBuf, s.hints.rows[y])
		if !valid {
			return 0, 0, false
		}
		for x, v := range next {
			if v != cellUnknown && !s.stack.set(g, x, y, v) {
				return 0, 0, false
			}
		}
		productive(start)
	}
	for x := range g.w {
		start := len(s.stack.changes)
		for y := range g.h {
			s.colBuf[y] = g.cells[y][x]
		}
		next, valid := deduce(s.colBuf, s.hints.cols[x])
		if !valid {
			return 0, 0, false
		}
		for y, v := range next {
			if v != cellUnknown && !s.stack.set(g, x, y, v) {
				return 0, 0, false
			}
		}
		productive(start)
	}
	return len(s.stack.changes) - before, lines, true
}

func (s *logicSolver) probe() (int, bool) {
	g := &s.g
	for y := range g.h {
		for x := range g.w {
			if g.cells[y][x] != cellUnknown {
				continue
			}
			for _, guess := range [2]cellState{cellFilled, cellEmpty} {
				if s.consistent(x, y, guess) {
					continue
				}
				other := cellFilled
				if guess == cellFilled {
					other = cellEmpty
				}
				if !s.stack.set(g, x, y, other) {
					return 0, false
				}
				return 1, true
			}
		}
	}
	return 0, true
}

func (s *logicSolver) consistent(x, y int, guess cellState) bool {
	mark := s.stack.mark()
	defer s.stack.revert(&s.g, mark)
	s.stack.set(&s.g, x, y, guess)
	for {
		changed, ok := sweepLines(&s.g, s.hints, &s.stack, s.rowBuf, s.colBuf)
		if !ok {
			return false
		}
		if !changed {
			return true
		}
	}
}

func overlapLine(line []cellState, hint []int) ([]cellState, bool) {
	n := len(line)
	blocks := hint
	if len(hint) == 1 && hint[0] == 0 {
		blocks = nil
	}
	left, ok := leftmostStarts(line, blocks)
	if !ok {
		return nil, false
	}
	right, ok := rightmostStarts(line, blocks)
	if !ok {
		return nil, false
	}
	result := make([]cellState, n)
	reach := make([]int, n+1)
	for j, length := range blocks {
		for c := right[j]; c < left[j]+length; c++ {
			result[c] = cellFilled
		}
		reach[left[j]]++
		reach[right[j]+length]--
	}
	cover := 0
	for c := range n {
		cover += reach[c]
		if cover == 0 {
			result[c] = cellEmpty
		}
	}
	return result, true
}

func rightmostStarts(line []cellState, blocks []int) ([]int, bool) {
	n := len(line)
	k := len(blocks)
	rev := make([]cellState, n)
	for i, c := range line {
		rev[n-1-i] = c
	}
	revBlocks := make([]int, k)
	for j, b := range blocks {
		revBlocks[k-1-j] = b
	}
	starts, ok := leftmostStarts(rev, revBlocks)
	if !ok {
		return nil, false
	}
	out := make([]int, k)
	for j, s := range starts {
		out[k-1-j] = n - s - revBlocks[j]
	}
	return out, true
}

func leftmostStarts(line []cellState, blocks []int) ([]int, bool) {
	n := len(line)
	k := len(blocks)
	stride := n + 2
	fit := make([]bool, (k+1)*stride)
	for i := 0; i <= n+1; i++ {
		fit[k*stride+i] = true
	}
	for i := n - 1; i >= 0; i-- {
		if line[i] == cellFilled {
			fit[k*stride+i] = false
		} else {
			fit[k*stride+i] = fit[k*stride+i+1]
		}
	}
	emptyRun := make([]int, n+1)
	for i, c := range line {
		emptyRun[i+1] = emptyRun[i]
		if c == cellEmpty {
			emptyRun[i+1]++
		}
	}
	placeable := func(j, s int) bool {
		e := s + blocks[j]
		if e > n || emptyRun[e] != emptyRun[s] {
			return false
		}
		if e == n {
			return j == k-1
		}
		return line[e] != cellFilled && fit[(j+1)*stride+e+1]
	}
	for j := k - 1; j >= 0; j-- {
		fit[j*stride+n] = false
		fit[j*stride+n+1] = false
		for i := n - 1; i >= 0; i-- {
			fit[j*stride+i] = placeable(j, i) || (line[i] != cellFilled && fit[j*stride+i+1])
		}
	}
	if !fit[0] {
		return nil, false
	}
	starts := make([]int, k)
	pos := 0
	for j := range k {
		for !placeable(j, pos) {
			pos++
		}
		starts[j] = pos
		pos += blocks[j] + 1
	}
	return starts, true
}
