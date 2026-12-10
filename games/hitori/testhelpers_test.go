package hitori

import (
	"context"
	"math/rand/v2"
)

// generateLatinSquare creates an NxN grid where each number 1..N appears
// exactly once in each row and column. Uses cyclic shifts with row and
// column shuffling.
func generateLatinSquare(size int) grid {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return generateLatinSquareSeeded(size, rng)
}

// generateValidMask determines which cells should be black. The mask
// satisfies: no adjacent black cells, and all white cells connected.
func generateValidMask(size int, blackRatio float64) [][]bool {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return generateValidMaskSeeded(size, blackRatio, rng)
}

func countPuzzleSolutions(puzzle grid, size, limit int) int {
	return countPuzzleSolutionsContext(context.Background(), puzzle, size, limit)
}

// Generate creates a Hitori puzzle of the given size. Returns the puzzle
// numbers grid or an error if generation fails after all attempts.
func Generate(size int, blackRatio float64) (grid, error) {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return GenerateSeeded(size, blackRatio, rng)
}

func GenerateSeeded(size int, blackRatio float64, rng *rand.Rand) (grid, error) {
	return GenerateSeededContext(context.Background(), size, blackRatio, rng)
}

func cellView(num rune, mark cellMark, isCursor, inCursorRow, inCursorCol, solved, conflict bool) string {
	return renderCellVisual(resolveCellVisual(num, mark, isCursor, inCursorRow, inCursorCol, solved, conflict))
}
