package nonogram

import (
	"context"
	"math/rand/v2"
	"strings"
)

const maxAttempts = 100

const lineSolvableDensityTarget = 0.72

func generateLineSolvableContext(ctx context.Context, mode NonogramMode, rng *rand.Rand) (grid, Hints, lineGrade) {
	var fallback Hints
	for attempt := range maxAttempts {
		if ctx.Err() != nil {
			return nil, Hints{}, lineGrade{}
		}
		// Ease toward the target over 50 attempts, then hold there.
		density := lerp(mode.Density, lineSolvableDensityTarget, min(1, float64(attempt)*0.02))
		s := generateRandomStateSeeded(mode.Height, mode.Width, density, rng)
		g := newGrid(s)
		hints := generateTomography(g)
		if !isValidPuzzle(hints, mode.Height, mode.Width) {
			continue
		}
		if grade := gradeLineSolve(hints, mode.Width, mode.Height); grade.Solved {
			return g, hints, grade
		}
		if fallback.rows == nil {
			fallback = hints
		}
	}
	return nil, fallback, lineGrade{}
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func generateRandomStateSeeded(h, w int, density float64, rng *rand.Rand) state {
	if h <= 0 || w <= 0 {
		return ""
	}

	density = max(0.1, min(0.9, density))

	var b strings.Builder
	b.Grow((w + 1) * h)

	for i := range h {
		rowDensity := density + (rng.Float64()-0.5)*0.3
		rowDensity = max(0.05, min(0.95, rowDensity))
		for range w {
			if rng.Float64() < rowDensity {
				b.WriteRune(filledTile)
			} else {
				b.WriteRune(emptyTile)
			}
		}
		if i < h-1 {
			b.WriteRune('\n')
		}
	}

	return state(b.String())
}

func isValidPuzzle(hints Hints, height, width int) bool {
	for _, rh := range hints.rows {
		if len(rh) == 1 && (rh[0] == 0 || rh[0] == width) {
			return false
		}
	}
	for _, ch := range hints.cols {
		if len(ch) == 1 && (ch[0] == 0 || ch[0] == height) {
			return false
		}
	}
	return true
}

type cellState int

const (
	cellUnknown cellState = iota
	cellEmpty
	cellFilled
)

type solutionGrid struct {
	cells [][]cellState
	w, h  int
}

type cellChange struct {
	x, y int
	prev cellState
}

type undoStack struct {
	changes []cellChange
}

func newSolutionGrid(w, h int) solutionGrid {
	cells := make([][]cellState, h)
	for y := range h {
		cells[y] = make([]cellState, w)
		for x := range w {
			cells[y][x] = cellUnknown
		}
	}
	return solutionGrid{cells: cells, w: w, h: h}
}

func (g *solutionGrid) isComplete() bool {
	for y := range g.h {
		for x := range g.w {
			if g.cells[y][x] == cellUnknown {
				return false
			}
		}
	}
	return true
}

func sweepLines(g *solutionGrid, hints Hints, stack *undoStack, rowBuf, colBuf []cellState) (changed, ok bool) {
	for y := range g.h {
		for x := range g.w {
			rowBuf[x] = g.cells[y][x]
		}

		newRow, valid := propagateLine(rowBuf[:g.w], hints.rows[y])
		if !valid {
			return changed, false
		}

		for x := range g.w {
			if g.cells[y][x] == cellUnknown && newRow[x] != cellUnknown {
				if !stack.set(g, x, y, newRow[x]) {
					return changed, false
				}
				changed = true
			}
		}
	}

	for x := range g.w {
		for y := range g.h {
			colBuf[y] = g.cells[y][x]
		}

		newCol, valid := propagateLine(colBuf[:g.h], hints.cols[x])
		if !valid {
			return changed, false
		}

		for y := range g.h {
			if g.cells[y][x] == cellUnknown && newCol[y] != cellUnknown {
				if !stack.set(g, x, y, newCol[y]) {
					return changed, false
				}
				changed = true
			}
		}
	}
	return changed, true
}

type lineGrade struct {
	Solved bool
	Rounds int
}

func gradeLineSolve(hints Hints, w, h int) lineGrade {
	g := newSolutionGrid(w, h)
	buf := make([]cellState, max(w, h))
	rowDirty := make([]bool, h)
	colDirty := make([]bool, w)
	for y := range rowDirty {
		rowDirty[y] = true
	}
	for x := range colDirty {
		colDirty[x] = true
	}
	var grade lineGrade
	for {
		changed := false
		for y := range h {
			if !rowDirty[y] {
				continue
			}
			rowDirty[y] = false
			copy(buf, g.cells[y])
			next, ok := propagateLine(buf[:w], hints.rows[y])
			if !ok {
				return lineGrade{}
			}
			for x, v := range next {
				if g.cells[y][x] == cellUnknown && v != cellUnknown {
					g.cells[y][x] = v
					colDirty[x] = true
					changed = true
				}
			}
		}
		for x := range w {
			if !colDirty[x] {
				continue
			}
			colDirty[x] = false
			for y := range h {
				buf[y] = g.cells[y][x]
			}
			next, ok := propagateLine(buf[:h], hints.cols[x])
			if !ok {
				return lineGrade{}
			}
			for y, v := range next {
				if g.cells[y][x] == cellUnknown && v != cellUnknown {
					g.cells[y][x] = v
					rowDirty[y] = true
					changed = true
				}
			}
		}
		if !changed {
			break
		}
		grade.Rounds++
	}
	grade.Solved = g.isComplete()
	return grade
}

func (s *undoStack) set(g *solutionGrid, x, y int, state cellState) bool {
	current := g.cells[y][x]
	if current == state {
		return true
	}
	if current != cellUnknown {
		return false
	}
	s.changes = append(s.changes, cellChange{x: x, y: y, prev: current})
	g.cells[y][x] = state
	return true
}

func propagateLine(line []cellState, hint []int) ([]cellState, bool) {
	n := len(line)
	blocks := hint
	if len(hint) == 1 && hint[0] == 0 {
		blocks = nil
	}
	k := len(blocks)

	ints := make([]int, 2*(n+1))
	emptyRun, fillDelta := ints[:n+1], ints[n+1:]
	for i, c := range line {
		emptyRun[i+1] = emptyRun[i]
		if c == cellEmpty {
			emptyRun[i+1]++
		}
	}
	fits := func(s, e int) bool {
		return s >= 0 && e <= n && emptyRun[e] == emptyRun[s]
	}

	stride := n + 1
	bools := make([]bool, 2*(k+1)*stride+n)
	pre, suf, canEmpty := bools[:(k+1)*stride], bools[(k+1)*stride:2*(k+1)*stride], bools[2*(k+1)*stride:]
	before := func(j, s int) bool {
		if s == 0 {
			return j == 0
		}
		return line[s-1] != cellFilled && pre[j*stride+s-1]
	}
	after := func(j, e int) bool {
		if e == n {
			return j == k
		}
		return line[e] != cellFilled && suf[j*stride+e+1]
	}

	pre[0] = true
	for i := 1; i <= n; i++ {
		for j := 0; j <= k; j++ {
			ok := line[i-1] != cellFilled && pre[j*stride+i-1]
			if !ok && j > 0 {
				s := i - blocks[j-1]
				ok = fits(s, i) && before(j-1, s)
			}
			pre[j*stride+i] = ok
		}
	}
	suf[k*stride+n] = true
	for i := n - 1; i >= 0; i-- {
		for j := k; j >= 0; j-- {
			ok := line[i] != cellFilled && suf[j*stride+i+1]
			if !ok && j < k {
				e := i + blocks[j]
				ok = fits(i, e) && after(j+1, e)
			}
			suf[j*stride+i] = ok
		}
	}
	if !suf[0] {
		return nil, false
	}

	for c := range n {
		if line[c] == cellFilled {
			continue
		}
		for j := 0; j <= k; j++ {
			if pre[j*stride+c] && suf[j*stride+c+1] {
				canEmpty[c] = true
				break
			}
		}
	}
	for j, length := range blocks {
		for s := 0; s+length <= n; s++ {
			if fits(s, s+length) && before(j, s) && after(j+1, s+length) {
				fillDelta[s]++
				fillDelta[s+length]--
			}
		}
	}

	result := make([]cellState, n)
	cover := 0
	for c := range n {
		cover += fillDelta[c]
		switch canFill := cover > 0; {
		case canFill && !canEmpty[c]:
			result[c] = cellFilled
		case !canFill && canEmpty[c]:
			result[c] = cellEmpty
		case !canFill && !canEmpty[c]:
			return nil, false
		}
	}
	return result, true
}
