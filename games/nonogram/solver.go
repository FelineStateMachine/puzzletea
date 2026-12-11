package nonogram

import "context"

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
