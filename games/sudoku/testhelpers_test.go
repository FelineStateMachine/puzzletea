package sudoku

import "math/rand/v2"

// newRNG creates a fresh non-deterministic RNG.
func newRNG() *rand.Rand {
	return rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
}

// isValid checks whether placing val at (x, y) in the grid is valid.
func isValid(g *grid, val, x, y int) bool {
	for i := range gridSize {
		if i != x && g[y][i].v == val {
			return false
		}
		if i != y && g[i][x].v == val {
			return false
		}
	}
	boxX, boxY := (x/3)*3, (y/3)*3
	for by := boxY; by < boxY+3; by++ {
		for bx := boxX; bx < boxX+3; bx++ {
			if (bx != x || by != y) && g[by][bx].v == val {
				return false
			}
		}
	}
	return true
}

// fillGrid fills an empty grid with a random valid sudoku solution using backtracking.
func fillGrid(g *grid) bool {
	rng := newRNG()
	return fillGridSeeded(g, rng)
}

// GenerateProvidedCells generates a random sudoku puzzle with providedCount
// given cells.
func GenerateProvidedCells(providedCount int) []cell {
	return GenerateProvidedCellsSeeded(providedCount, newRNG())
}
