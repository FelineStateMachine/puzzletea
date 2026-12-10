package takuzu

import "math/rand/v2"

// generateComplete fills an empty grid with a valid Takuzu solution using
// backtracking with retry on failure.
func generateComplete(size int) grid {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return generateCompleteSeeded(size, rng)
}

func fillGrid(g grid, size int) bool {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return fillGridSeeded(g, size, rng)
}

func fillGridSeeded(g grid, size int, rng *rand.Rand) bool {
	stats := newLineStats(g, size)
	return fillGridSeededWithStats(g, size, rng, stats)
}

func fillGridSeededWithStats(g grid, size int, rng *rand.Rand, stats *lineStats) bool {
	nodes := -1
	return fillGridBudgeted(g, size, rng, stats, &nodes)
}

// generatePuzzle removes cells from a complete grid to create a puzzle with a unique solution.
func generatePuzzle(complete grid, size int, prefilled float64) (puzzle grid, provided [][]bool) {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return generatePuzzleSeeded(complete, size, prefilled, rng)
}

// countSolutions counts solutions of the grid up to limit.
func countSolutions(g grid, size, limit int) int {
	return newLineSolver(size).countGrid(g, limit)
}

func rowFilled(g grid, y, size int) bool {
	for x := range size {
		if g[y][x] == emptyCell {
			return false
		}
	}
	return true
}

func colFilled(g grid, x, size int) bool {
	for y := range size {
		if g[y][x] == emptyCell {
			return false
		}
	}
	return true
}
