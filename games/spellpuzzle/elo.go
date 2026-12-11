package spellpuzzle

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

func spawnElo(_ context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	mode := spellPuzzleModeForElo(elo)
	var bestPuzzle GeneratedPuzzle
	var bestReport difficulty.Report
	haveBest := false
	var lastErr error
	for candidate := range difficulty.CandidateCount(elo) {
		puzzle, err := GeneratePuzzleSeeded(mode, randForElo(spellPuzzleCandidateSeed(seed, candidate), elo))
		if err != nil {
			lastErr = err
			continue
		}
		report := scoreEloPuzzle(elo, puzzle)
		if difficulty.BetterCandidate(report, bestReport, elo, haveBest) {
			bestPuzzle = puzzle
			bestReport = report
			haveBest = true
		}
	}
	if !haveBest {
		if lastErr == nil {
			lastErr = errors.New("unable to generate Elo spell puzzle")
		}
		return nil, difficulty.Report{}, lastErr
	}

	g, err := New(mode, bestPuzzle)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return g, bestReport, nil
}

const bonusWindowSpread = 0.25

func spellPuzzleModeForElo(elo difficulty.Elo) SpellPuzzleMode {
	index := difficulty.Band(elo, len(eloBands))
	band := eloBands[index]
	t := bandPosition(elo, index, len(eloBands))

	boardWords := band.BoardWords[0] + int(math.Round(t*float64(band.BoardWords[1]-band.BoardWords[0])))
	minBonus := int(math.Floor(bonusWordsAt(band, t-bonusWindowSpread)))
	maxBonus := int(math.Ceil(bonusWordsAt(band, t+bonusWindowSpread)))
	return SpellPuzzleMode{
		BankSize:       band.BankSize,
		BoardWordCount: boardWords,
		MinBonusWords:  minBonus,
		MaxBonusWords:  max(maxBonus, 1),
	}
}

func bandPosition(elo difficulty.Elo, index, n int) float64 {
	span := float64(difficulty.SoftCapElo) / float64(n)
	return min(max((float64(difficulty.ClampElo(elo))-float64(index)*span)/span, 0), 1)
}

func bonusWordsAt(band eloBand, t float64) float64 {
	t = min(max(t, 0), 1)
	lo := math.Log1p(float64(band.BonusWords[0]))
	hi := math.Log1p(float64(band.BonusWords[1]))
	return math.Expm1(lo + t*(hi-lo))
}

func randForElo(seed string, elo difficulty.Elo) *rand.Rand {
	sum := sha256.Sum256([]byte("spellpuzzle\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

func spellPuzzleCandidateSeed(seed string, candidate int) string {
	if candidate == 0 {
		return seed
	}
	return seed + "\x00candidate:" + strconv.Itoa(candidate)
}

func scoreEloPuzzle(target difficulty.Elo, puzzle GeneratedPuzzle) difficulty.Report {
	metrics := spellPuzzleMetrics(puzzle)
	score := normalizedMetric(metrics["bank_size"], 5, 9)*0.25 +
		normalizedMetric(metrics["board_word_count"], 3, 9)*0.20 +
		normalizedMetric(metrics["crossing_count"], 2, 9)*0.10 +
		normalizedMetric(metrics["average_word_length"], 3.5, 7)*0.15 +
		normalizedMetric(math.Log2(1+metrics["bonus_word_count"]), 1, 8)*0.30

	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))),
		Confidence: difficulty.ConfidenceMedium,
		Metrics:    metrics,
	}
}

func spellPuzzleMetrics(puzzle GeneratedPuzzle) difficulty.Metrics {
	minLength, maxLength, averageLength := wordLengthStats(puzzle.Placements)
	repeatedLetters, entropy := bankLetterStats(puzzle.Bank)
	board := buildBoard(puzzle.Placements)

	return difficulty.Metrics{
		"bank_size":           float64(len([]rune(puzzle.Bank))),
		"board_word_count":    float64(len(puzzle.Placements)),
		"bonus_word_count":    float64(len(puzzle.BonusWords)),
		"allowed_word_count":  float64(len(puzzle.AllowedWord)),
		"min_word_length":     float64(minLength),
		"max_word_length":     float64(maxLength),
		"average_word_length": averageLength,
		"crossing_count":      float64(crossingCount(puzzle.Placements)),
		"repeated_letters":    float64(repeatedLetters),
		"letter_entropy":      entropy,
		"board_width":         float64(board.Width),
		"board_height":        float64(board.Height),
		"occupied_cell_count": float64(occupiedCellCount(board)),
		"solution_count":      float64(countBoardSolutions(puzzle.Placements, puzzle.AllowedWord, 2)),
	}
}

func wordLengthStats(placements []WordPlacement) (minLength, maxLength int, average float64) {
	if len(placements) == 0 {
		return 0, 0, 0
	}

	minLength = len(placements[0].Text)
	total := 0
	for _, placement := range placements {
		length := len(placement.Text)
		minLength = min(minLength, length)
		maxLength = max(maxLength, length)
		total += length
	}
	return minLength, maxLength, float64(total) / float64(len(placements))
}

func bankLetterStats(bank string) (repeatedLetters int, entropy float64) {
	counts := make(map[rune]int)
	for _, letter := range bank {
		counts[letter]++
	}
	for _, count := range counts {
		if count > 1 {
			repeatedLetters += count - 1
		}
		probability := float64(count) / float64(len([]rune(bank)))
		entropy -= probability * math.Log2(probability)
	}
	return repeatedLetters, entropy
}

func crossingCount(placements []WordPlacement) int {
	counts := make(map[Position]int)
	for _, placement := range placements {
		for _, pos := range placement.Positions() {
			counts[pos]++
		}
	}

	crossings := 0
	for _, count := range counts {
		if count > 1 {
			crossings++
		}
	}
	return crossings
}

func occupiedCellCount(board board) int {
	count := 0
	for y := range board.Cells {
		for x := range board.Cells[y] {
			if board.Cells[y][x].Occupied {
				count++
			}
		}
	}
	return count
}

func normalizedMetric(value, low, high float64) float64 {
	if value <= low {
		return 0
	}
	if value >= high {
		return 1
	}
	return (value - low) / (high - low)
}

func countBoardSolutions(slots []WordPlacement, words []string, limit int) int {
	byLength := make(map[int][]string)
	for _, word := range words {
		byLength[len(word)] = append(byLength[len(word)], word)
	}
	letters := make(map[Position]byte)
	owners := make(map[Position]int)
	used := make(map[string]bool)
	count := 0
	var fill func(int)
	fill = func(i int) {
		if i == len(slots) {
			count++
			return
		}
		for _, word := range byLength[len(slots[i].Text)] {
			if count >= limit {
				return
			}
			if used[word] || !fitsSlot(slots[i], word, letters) {
				continue
			}
			positions := slots[i].Positions()
			for j, pos := range positions {
				letters[pos] = word[j]
				owners[pos]++
			}
			used[word] = true
			fill(i + 1)
			used[word] = false
			for _, pos := range positions {
				owners[pos]--
				if owners[pos] == 0 {
					delete(letters, pos)
				}
			}
		}
	}
	fill(0)
	return count
}

func fitsSlot(slot WordPlacement, word string, letters map[Position]byte) bool {
	for i, pos := range slot.Positions() {
		if letter, ok := letters[pos]; ok && letter != word[i] {
			return false
		}
	}
	return true
}
