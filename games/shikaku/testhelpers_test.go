package shikaku

import "math/rand/v2"

// GeneratePuzzle creates a Shikaku puzzle with random RNG.
func GeneratePuzzle(width, height, maxRectSize int) (Puzzle, error) {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return GeneratePuzzleSeeded(width, height, maxRectSize, rng)
}
