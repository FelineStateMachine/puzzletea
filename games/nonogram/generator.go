package nonogram

import (
	"context"
	"math/rand/v2"
	"strings"
	"time"
)

const maxAttempts = 100

func GenerateRandomTomography(mode NonogramMode) Hints {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return GenerateRandomTomographySeeded(mode, rng)
}

func GenerateRandomTomographySeeded(mode NonogramMode, rng *rand.Rand) Hints {
	return GenerateRandomTomographySeededContext(context.Background(), mode, rng)
}

func GenerateRandomTomographySeededContext(ctx context.Context, mode NonogramMode, rng *rand.Rand) Hints {
	maxDim := max(mode.Width, mode.Height)
	timeout := time.Duration(maxDim) * time.Second

	for attempt := range maxAttempts {
		if ctx.Err() != nil {
			return Hints{}
		}
		density := lerp(mode.Density, 0.5, float64(attempt)*0.02)
		s := generateRandomStateSeeded(mode.Height, mode.Width, density, rng)
		g := newGrid(s)
		hints := generateTomography(g)
		if !isValidPuzzle(hints, mode.Height, mode.Width) {
			continue
		}
		attemptCtx, cancel := context.WithTimeout(ctx, timeout)
		count := countSolutions(hints, mode.Width, mode.Height, 2, attemptCtx)
		cancel()
		if count == 1 {
			return hints
		}
	}
	return Hints{}
}

// lineSolvableDensityTarget is the density that rejected attempts drift
// toward. Denser random grids are far more often line-solvable.
const lineSolvableDensityTarget = 0.72

// generateLineSolvableContext samples grids until one is line-solvable,
// drifting density upward on each retry. If none is found it returns the first
// valid grid with an unsolved grade, so callers can still produce a puzzle.
func generateLineSolvableContext(ctx context.Context, mode NonogramMode, rng *rand.Rand) (Hints, lineGrade) {
	var fallback Hints
	for attempt := range maxAttempts {
		if ctx.Err() != nil {
			return Hints{}, lineGrade{}
		}
		density := lerp(mode.Density, lineSolvableDensityTarget, float64(attempt)*0.02)
		s := generateRandomStateSeeded(mode.Height, mode.Width, density, rng)
		hints := generateTomography(newGrid(s))
		if !isValidPuzzle(hints, mode.Height, mode.Width) {
			continue
		}
		if grade := gradeLineSolve(hints, mode.Width, mode.Height); grade.Solved {
			return hints, grade
		}
		if fallback.rows == nil {
			fallback = hints
		}
	}
	return fallback, lineGrade{}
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

func countSolutions(hints Hints, w, h, limit int, ctx context.Context) int {
	g := newSolutionGrid(w, h)
	stack := undoStack{
		changes: make([]cellChange, 0, w*h),
	}
	return countSolutionsRecursive(&g, hints, limit, ctx, &stack)
}

func countSolutionsRecursive(
	g *solutionGrid,
	hints Hints,
	limit int,
	ctx context.Context,
	stack *undoStack,
) int {
	if limit <= 0 {
		return 0
	}
	select {
	case <-ctx.Done():
		return -1
	default:
	}

	mark := stack.mark()
	if !propagateInPlace(g, hints, ctx, stack) {
		stack.revert(g, mark)
		return 0
	}

	if g.isComplete() {
		stack.revert(g, mark)
		return 1
	}

	x, y, ok := pickMostConstrainedCell(*g, hints)
	if !ok {
		stack.revert(g, mark)
		return 0
	}

	count := 0
	branchOrder := [2]cellState{cellFilled, cellEmpty}
	for _, value := range branchOrder {
		branchMark := stack.mark()
		if stack.set(g, x, y, value) {
			n := countSolutionsRecursive(g, hints, limit-count, ctx, stack)
			if n < 0 {
				stack.revert(g, mark)
				return n
			}
			count += n
			if count >= limit {
				stack.revert(g, mark)
				return count
			}
		}
		stack.revert(g, branchMark)
	}

	stack.revert(g, mark)
	return count
}

func propagateInPlace(g *solutionGrid, hints Hints, ctx context.Context, stack *undoStack) bool {
	rowBuf := make([]cellState, g.w)
	colBuf := make([]cellState, g.h)

	for {
		select {
		case <-ctx.Done():
			return false
		default:
		}
		changed, ok := sweepLines(g, hints, stack, rowBuf, colBuf)
		if !ok {
			return false
		}
		if !changed {
			return true
		}
	}
}

// sweepLines runs one pass of single-line reasoning over every row, then every
// column. It reports whether any cell was decided and whether the grid is
// still consistent.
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

// lineGrade describes how far pure single-line reasoning gets on a puzzle.
type lineGrade struct {
	Solved bool // every cell decided; this also proves the solution is unique
	Rounds int  // full row+column sweeps that decided at least one cell
}

// gradeLineSolve applies single-line reasoning until it stalls. Puzzles it
// finishes are the "simple" nonograms of Batenburg and Kosters: solvable by a
// human one line at a time, without guessing.
func gradeLineSolve(hints Hints, w, h int) lineGrade {
	g := newSolutionGrid(w, h)
	stack := undoStack{changes: make([]cellChange, 0, w*h)}
	rowBuf := make([]cellState, w)
	colBuf := make([]cellState, h)
	var grade lineGrade
	for {
		changed, ok := sweepLines(&g, hints, &stack, rowBuf, colBuf)
		if !ok {
			return lineGrade{}
		}
		if !changed {
			break
		}
		grade.Rounds++
	}
	grade.Solved = g.isComplete()
	return grade
}

func (s *undoStack) mark() int {
	return len(s.changes)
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

func (s *undoStack) revert(g *solutionGrid, mark int) {
	for i := len(s.changes) - 1; i >= mark; i-- {
		change := s.changes[i]
		g.cells[change.y][change.x] = change.prev
	}
	s.changes = s.changes[:mark]
}

func pickMostConstrainedCell(g solutionGrid, hints Hints) (x, y int, ok bool) {
	firstX, firstY := -1, -1
	bestNeighborScore := -1
	bestHintWeight := -1

	for yy := range g.h {
		for xx := range g.w {
			if g.cells[yy][xx] != cellUnknown {
				continue
			}
			if firstX < 0 {
				firstX, firstY = xx, yy
			}

			neighborScore := 0
			if yy > 0 && g.cells[yy-1][xx] != cellUnknown {
				neighborScore++
			}
			if yy+1 < g.h && g.cells[yy+1][xx] != cellUnknown {
				neighborScore++
			}
			if xx > 0 && g.cells[yy][xx-1] != cellUnknown {
				neighborScore++
			}
			if xx+1 < g.w && g.cells[yy][xx+1] != cellUnknown {
				neighborScore++
			}

			hintWeight := len(hints.rows[yy]) + len(hints.cols[xx])
			if neighborScore > bestNeighborScore ||
				(neighborScore == bestNeighborScore && hintWeight > bestHintWeight) {
				bestNeighborScore = neighborScore
				bestHintWeight = hintWeight
				x, y = xx, yy
				ok = true
			}
		}
	}

	if firstX < 0 {
		return 0, 0, false
	}
	if bestNeighborScore <= 0 {
		return firstX, firstY, true
	}
	return x, y, ok
}

// propagateLine returns the cells every valid arrangement of hint agrees on,
// or false when no arrangement fits line. It uses the standard prefix/suffix
// dynamic program over (block, position), so it runs in O(len(line) *
// len(hint)) without enumerating arrangements.
func propagateLine(line []cellState, hint []int) ([]cellState, bool) {
	n := len(line)
	blocks := hint
	if len(hint) == 1 && hint[0] == 0 {
		blocks = nil
	}
	k := len(blocks)

	// emptyRun[i] counts cells in line[:i] that are known empty, so a span
	// [s, e) can hold a block when emptyRun[e]-emptyRun[s] == 0.
	emptyRun := make([]int, n+1)
	for i, c := range line {
		emptyRun[i+1] = emptyRun[i]
		if c == cellEmpty {
			emptyRun[i+1]++
		}
	}
	fits := func(s, e int) bool {
		return s >= 0 && e <= n && emptyRun[e] == emptyRun[s]
	}

	// pre[j*(n+1)+i]: line[:i] can hold exactly the first j blocks.
	// suf[j*(n+1)+i]: line[i:] can hold exactly blocks j..k-1.
	stride := n + 1
	pre := make([]bool, (k+1)*stride)
	suf := make([]bool, (k+1)*stride)
	before := func(j, s int) bool { // blocks < j fit before a block starting at s
		if s == 0 {
			return j == 0
		}
		return line[s-1] != cellFilled && pre[j*stride+s-1]
	}
	after := func(j, e int) bool { // blocks >= j fit after a block ending at e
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

	canEmpty := make([]bool, n)
	fillDelta := make([]int, n+1)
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

func generateLinePossibilities(length int, hint []int) [][]cellState {
	if len(hint) == 0 || (len(hint) == 1 && hint[0] == 0) {
		result := make([]cellState, length)
		for i := range result {
			result[i] = cellEmpty
		}
		return [][]cellState{result}
	}

	totalFilled := 0
	for _, h := range hint {
		totalFilled += h
	}
	minLength := totalFilled + len(hint) - 1
	if minLength > length {
		return nil
	}

	return generateLinePossibilitiesRecursive(length, hint, 0, 0, make([]cellState, 0, length))
}

func generateLinePossibilitiesRecursive(length int, hint []int, hintIdx, pos int, current []cellState) [][]cellState {
	if hintIdx == len(hint) {
		for len(current) < length {
			current = append(current, cellEmpty)
		}
		return [][]cellState{append([]cellState(nil), current...)}
	}

	blockLen := hint[hintIdx]
	remainingHints := hint[hintIdx+1:]
	remainingFilled := 0
	for _, h := range remainingHints {
		remainingFilled += h
	}
	minRemaining := remainingFilled + len(remainingHints)

	maxStart := length - blockLen - minRemaining

	var results [][]cellState

	for start := pos; start <= maxStart; start++ {
		newCurrent := append([]cellState(nil), current...)

		for i := len(current); i < start; i++ {
			newCurrent = append(newCurrent, cellEmpty)
		}

		for range blockLen {
			newCurrent = append(newCurrent, cellFilled)
		}

		if hintIdx < len(hint)-1 {
			newCurrent = append(newCurrent, cellEmpty)
		}
		results = append(results, generateLinePossibilitiesRecursive(length, hint, hintIdx+1, len(newCurrent), newCurrent)...)
	}

	return results
}
