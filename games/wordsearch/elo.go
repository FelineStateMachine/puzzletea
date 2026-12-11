package wordsearch

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

type wordSearchEloSpec struct {
	width       int
	height      int
	wordCount   int
	minWordLen  int
	maxWordLen  int
	allowedDirs []Direction
}

func spawnElo(_ context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	var bestSpec wordSearchEloSpec
	var bestGrid grid
	var bestWords []Word
	var bestReport difficulty.Report
	haveBest := false
	for candidate := range difficulty.CandidateCount(elo) {
		spec := wordSearchSpecForElo(wordSearchCandidateElo(elo, candidate))
		rng := wordSearchEloRNG(wordSearchCandidateSeed(seed, candidate), elo)
		g, words, stats := generateWordSearchSeededWithStats(
			spec.width,
			spec.height,
			spec.wordCount,
			spec.minWordLen,
			spec.maxWordLen,
			spec.allowedDirs,
			rng,
		)
		report := wordSearchDifficultyReport(elo, spec, words, stats)
		if difficulty.BetterCandidate(report, bestReport, elo, haveBest) {
			bestSpec = spec
			bestGrid = g
			bestWords = words
			bestReport = report
			haveBest = true
		}
	}

	mode := WordSearchMode{
		Width:       bestSpec.width,
		Height:      bestSpec.height,
		WordCount:   bestSpec.wordCount,
		MinWordLen:  bestSpec.minWordLen,
		MaxWordLen:  bestSpec.maxWordLen,
		AllowedDirs: bestSpec.allowedDirs,
	}

	gamer, err := New(mode, bestGrid, bestWords)
	if err != nil {
		return nil, difficulty.Report{}, err
	}

	return gamer, bestReport, nil
}

// Rating anchors. The easiest puzzle (a 10x10 grid with four 3-letter words
// read left to right) scores 0 on every term; the hardest (a 20x20 grid with
// twenty 8-10 letter words in all eight directions) scores 1 on every term.
// wordSearchSpecForElo walks the same ranges, so every target is reachable.
const (
	minEloCells   = 100
	maxEloCells   = 400
	minEloWords   = 4
	maxEloWords   = 20
	minEloWordLen = 3.0
	maxEloWordLen = 9.0
	minEloDecoys  = 88
	maxEloDecoys  = 215
	// maxEloDirectionWeight is the mean direction weight when words use all
	// eight directions evenly.
	maxEloDirectionWeight = 0.5
)

// wordSearchSpecForElo maps the target onto grid size, word count, word
// length and allowed directions, each moving linearly with the target so the
// rating terms in wordSearchActualElo track it.
func wordSearchSpecForElo(elo difficulty.Elo) wordSearchEloSpec {
	score := difficulty.Score01(elo)

	side := int(math.Round(math.Sqrt(minEloCells + score*(maxEloCells-minEloCells))))
	dirCount := 1 + int(math.Round(score*float64(len(selectionDirections)-1)))

	centerLen := minEloWordLen + score*(maxEloWordLen-minEloWordLen)
	minLen := int(math.Floor(centerLen - score))
	maxLen := min(int(math.Ceil(centerLen+score)), side)
	maxLen = max(maxLen, minLen)
	wordCount := minEloWords + int(math.Round(score*(maxEloWords-minEloWords)))

	return wordSearchEloSpec{
		width:       side,
		height:      side,
		wordCount:   wordCount,
		minWordLen:  minLen,
		maxWordLen:  maxLen,
		allowedDirs: append([]Direction(nil), selectionDirections[:dirCount]...),
	}
}

// wordSearchCandidateElo spreads candidate specs around the target (0, +s,
// -s, +2s, ...) so rounding in the spec does not pin every candidate to the
// same side of it.
func wordSearchCandidateElo(elo difficulty.Elo, candidate int) difficulty.Elo {
	const step = 25
	offset := (candidate + 1) / 2 * step
	if candidate%2 == 0 {
		offset = -offset
	}
	return difficulty.ClampElo(elo + difficulty.Elo(offset))
}

func wordSearchEloRNG(seed string, elo difficulty.Elo) *rand.Rand {
	h := fnv.New64a()
	_, _ = h.Write([]byte("wordsearch"))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(seed))
	_, _ = h.Write([]byte(fmt.Sprintf("\x00%d", elo)))
	s := h.Sum64()
	return rand.New(rand.NewPCG(s, ^s))
}

func wordSearchCandidateSeed(seed string, candidate int) string {
	if candidate == 0 {
		return seed
	}
	return seed + fmt.Sprintf("\x00candidate:%d", candidate)
}

func wordSearchDifficultyReport(
	target difficulty.Elo,
	spec wordSearchEloSpec,
	words []Word,
	stats placementStats,
) difficulty.Report {
	metrics := wordSearchDifficultyMetrics(spec, words, stats)
	actual := wordSearchActualElo(metrics)

	confidence := difficulty.ConfidenceHigh
	if stats.PlacedWords != stats.TargetWords {
		confidence = difficulty.ConfidenceMedium
	}

	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  actual,
		Confidence: confidence,
		Metrics:    metrics,
	}
}

func wordSearchDifficultyMetrics(spec wordSearchEloSpec, words []Word, stats placementStats) difficulty.Metrics {
	occupied := occupiedWordCells(words)
	totalCells := spec.width * spec.height
	avgWordLen, maxWordLen := wordLengthMetrics(words)
	uniqueDirs := uniqueDirectionCount(words)
	fallbackRate := 0.0
	if stats.TargetWords > 0 {
		fallbackRate = float64(stats.FallbackUsed) / float64(stats.TargetWords)
	}

	return difficulty.Metrics{
		"width":             float64(spec.width),
		"height":            float64(spec.height),
		"cells":             float64(totalCells),
		"target_words":      float64(stats.TargetWords),
		"placed_words":      float64(stats.PlacedWords),
		"failed_words":      float64(stats.FailedWords),
		"success_rate":      stats.SuccessRate(),
		"avg_word_length":   avgWordLen,
		"max_word_length":   float64(maxWordLen),
		"unique_directions": float64(uniqueDirs),
		"occupied_cells":    float64(occupied),
		"decoy_cells":       float64(totalCells - occupied),
		"direction_weight":  directionWeight(words),
		"density":           safeRatio(occupied, totalCells),
		"attempts_per_word": stats.AttemptsPerWord(),
		"fallback_rate":     fallbackRate,
	}
}

// wordSearchActualElo rates search area, filler letters, word count, word
// length and how many words run backward or diagonally.
func wordSearchActualElo(metrics difficulty.Metrics) difficulty.Elo {
	score := 0.20*normalize(metrics["cells"], minEloCells, maxEloCells) +
		0.10*normalize(metrics["decoy_cells"], minEloDecoys, maxEloDecoys) +
		0.25*normalize(metrics["placed_words"], minEloWords, maxEloWords) +
		0.15*normalize(metrics["avg_word_length"], minEloWordLen, maxEloWordLen) +
		0.30*normalize(metrics["direction_weight"], 0, maxEloDirectionWeight)

	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

// directionWeight averages each word's direction weight: 0 for left to
// right, rising through down and the diagonals to 1 for up-left.
func directionWeight(words []Word) float64 {
	if len(words) == 0 {
		return 0
	}
	last := float64(len(selectionDirections) - 1)
	total := 0.0
	for _, word := range words {
		total += float64(word.Direction) / last
	}
	return total / float64(len(words))
}

func occupiedWordCells(words []Word) int {
	seen := make(map[Position]struct{})
	for i := range words {
		for _, pos := range words[i].Positions() {
			seen[pos] = struct{}{}
		}
	}
	return len(seen)
}

func wordLengthMetrics(words []Word) (float64, int) {
	if len(words) == 0 {
		return 0, 0
	}

	total := 0
	maxLen := 0
	for _, word := range words {
		length := len(word.Text)
		total += length
		if length > maxLen {
			maxLen = length
		}
	}
	return float64(total) / float64(len(words)), maxLen
}

func uniqueDirectionCount(words []Word) int {
	seen := make(map[Direction]struct{})
	for _, word := range words {
		seen[word.Direction] = struct{}{}
	}
	return len(seen)
}

func safeRatio(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

func normalize(value, min, max float64) float64 {
	if max <= min {
		return 0
	}
	if value <= min {
		return 0
	}
	if value >= max {
		return 1
	}
	return (value - min) / (max - min)
}
