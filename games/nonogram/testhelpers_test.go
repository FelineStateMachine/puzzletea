package nonogram

import (
	"context"
	"math/rand/v2"
	"time"
)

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

func (s *undoStack) mark() int {
	return len(s.changes)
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
