package wordsearch

import "math/rand/v2"

func GenerateWordSearch(width, height, wordCount, minLen, maxLen int, allowedDirs []Direction) (grid, []Word) {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return GenerateWordSearchSeeded(width, height, wordCount, minLen, maxLen, allowedDirs, rng)
}

func GenerateWordSearchSeeded(width, height, wordCount, minLen, maxLen int, allowedDirs []Direction, rng *rand.Rand) (grid, []Word) {
	g, placedWords, _ := generateWordSearchSeededWithStats(
		width,
		height,
		wordCount,
		minLen,
		maxLen,
		allowedDirs,
		rng,
	)
	return g, placedWords
}

func tryPlaceWordSeeded(g grid, text string, allowedDirs []Direction, maxAttempts int, rng *rand.Rand) *Word {
	word, _ := tryPlaceWordSeededWithFallback(g, &wordIndex{}, text, allowedDirs, maxAttempts, rng)
	return word
}
