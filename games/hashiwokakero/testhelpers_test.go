package hashiwokakero

import "math/rand/v2"

// GeneratePuzzle creates a solvable hashiwokakero puzzle for the given mode.
func GeneratePuzzle(mode HashiMode) (Puzzle, error) {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return GeneratePuzzleSeeded(mode, rng)
}

// placeIslands randomly places islands on the grid.
// Islands must share rows or columns with at least one other island to allow bridges.
func placeIslands(width, height, count int) []Island {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return placeIslandsSeeded(width, height, count, rng)
}

// buildSpanningTreeSeeded connects all islands using a randomized approach.
// Returns false if unable to connect all islands.
func buildSpanningTreeSeeded(p *Puzzle, rng *rand.Rand) bool {
	return buildSpanningTreeWithPairsSeeded(p, connectableIslandPairs(p), rng)
}

// addExtraBridgesSeeded adds additional bridges beyond the spanning tree for complexity.
func addExtraBridgesSeeded(p *Puzzle, rng *rand.Rand) {
	addExtraBridgesWithPairsSeeded(p, connectableIslandPairs(p), rng)
}
