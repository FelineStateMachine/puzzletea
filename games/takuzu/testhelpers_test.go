package takuzu

import "math/rand/v2"

// generateComplete fills an empty grid with a valid Takuzu solution using
// backtracking with retry on failure.
func generateComplete(size int) grid {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return generateCompleteSeeded(size, rng)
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
