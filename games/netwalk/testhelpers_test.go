package netwalk

import "math/rand/v2"

func GenerateSeeded(size, targetActive int, rng *rand.Rand) (Puzzle, error) {
	return generateSeededWithProfile(size, targetActive, legacyGenerateProfile, rng)
}
