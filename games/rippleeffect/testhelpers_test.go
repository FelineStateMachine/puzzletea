package rippleeffect

import "math/rand/v2"

func GeneratePuzzleSeeded(width, height, maxCage int, givenRatio float64, rng *rand.Rand) (Puzzle, error) {
	return generatePuzzleSeededWithProfile(width, height, maxCage, givenRatio, defaultGenerationProfile(maxCage), rng)
}

func defaultGenerationProfile(maxCage int) generationProfile {
	return generationProfile{
		cageWeights:       defaultCageWeights(maxCage),
		frontierSamples:   1,
		shapeBias:         shapeBiasNeutral,
		minGivensByCage:   make([]int, maxCage+1),
		maxSingletonCages: -1,
	}
}

func NewMode(size, maxCage int, givenRatio float64) Mode {
	return NewModeWithProfile(size, maxCage, givenRatio, defaultGenerationProfile(maxCage))
}
