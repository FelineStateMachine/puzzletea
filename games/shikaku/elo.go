package shikaku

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

func (s ShikakuMode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return generateShikakuElo(ctx, seed, elo, []ShikakuMode{s})
}

func generateShikakuElo(_ context.Context, seed string, elo difficulty.Elo, modes []ShikakuMode) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	var bestMode ShikakuMode
	var bestPuzzle Puzzle
	var bestReport difficulty.Report
	haveBest := false
	var lastErr error
	candidate := 0
	for _, base := range modes {
		count := shikakuCandidateCount(base, elo)
		for i := range count {
			mode := base
			mode.MaxRectSize = shikakuCandidateRectSize(base.MaxRectSize, i, count)
			rng := shikakuEloRNG(shikakuCandidateSeed(seed, candidate), elo)
			candidate++
			puzzle, err := GeneratePuzzleSeeded(mode.Width, mode.Height, mode.MaxRectSize, rng)
			if err != nil {
				lastErr = err
				continue
			}
			report := scoreShikakuElo(elo, mode, puzzle)
			if difficulty.BetterCandidate(report, bestReport, elo, haveBest) {
				bestMode, bestPuzzle, bestReport = mode, puzzle, report
				haveBest = true
			}
			if shikakuCloseEnough(bestReport, elo) {
				return New(bestMode, bestPuzzle), bestReport, nil
			}
		}
	}
	if !haveBest {
		if lastErr == nil {
			lastErr = errors.New("unable to generate Elo shikaku")
		}
		return nil, difficulty.Report{}, lastErr
	}
	return New(bestMode, bestPuzzle), bestReport, nil
}

func shikakuCloseEnough(report difficulty.Report, elo difficulty.Elo) bool {
	delta := report.ActualElo - elo
	return report.Confidence == difficulty.ConfidenceHigh && delta >= -shikakuEloTolerance && delta <= shikakuEloTolerance
}

func shikakuCandidateRectSize(maxRectSize, candidate, count int) int {
	if maxRectSize <= shikakuMinRectSize || count <= 1 {
		return maxRectSize
	}
	return maxRectSize - candidate*(maxRectSize-shikakuMinRectSize)/(count-1)
}

func shikakuEloRNG(seed string, elo difficulty.Elo) *rand.Rand {
	sum := sha256.Sum256([]byte("shikaku\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

func shikakuCandidateSeed(seed string, candidate int) string {
	if candidate == 0 {
		return seed
	}
	return seed + "\x00candidate:" + strconv.Itoa(candidate)
}

func scoreShikakuElo(target difficulty.Elo, mode ShikakuMode, puzzle Puzzle) difficulty.Report {
	grade := gradeShikakuLogic(puzzle)
	solutions := 1
	if !grade.Solved {
		solutions = countShikakuSolutions(puzzle, 2)
	}
	metrics := shikakuDifficultyMetrics(mode, puzzle, solutions)
	addLogicMetrics(metrics, grade)
	confidence := difficulty.ConfidenceHigh
	if solutions != 1 {
		confidence = difficulty.ConfidenceLow
	}
	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  shikakuActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

func shikakuDifficultyMetrics(mode ShikakuMode, puzzle Puzzle, solutions int) difficulty.Metrics {
	cells := puzzle.Width * puzzle.Height
	clueCount := len(puzzle.Clues)
	metrics := difficulty.Metrics{
		"width":          float64(puzzle.Width),
		"height":         float64(puzzle.Height),
		"cells":          float64(cells),
		"clue_count":     float64(clueCount),
		"max_rect_size":  float64(mode.MaxRectSize),
		"solution_count": float64(solutions),
	}
	if cells == 0 || clueCount == 0 {
		return metrics
	}
	totalCandidates := 0
	maxCandidates := 0
	for _, clue := range puzzle.Clues {
		n := len((&puzzle).CandidateRectanglesForClue(clue.ID))
		totalCandidates += n
		maxCandidates = max(maxCandidates, n)
	}
	metrics["average_rect_area"] = float64(cells) / float64(clueCount)
	metrics["clue_density"] = float64(clueCount) / float64(cells)
	metrics["candidate_count"] = float64(totalCandidates)
	metrics["average_candidates"] = float64(totalCandidates) / float64(clueCount)
	metrics["max_candidates"] = float64(maxCandidates)
	return metrics
}

var techniqueEffort = [techCount]float64{
	techSingle:        0.1,
	techOverlap:       1,
	techHidden:        1.5,
	techBlock:         4,
	techContradiction: 10,
}

func addLogicMetrics(metrics difficulty.Metrics, grade logicGrade) {
	solved := 0.0
	if grade.Solved {
		solved = 1
	}
	effort := 0.0
	for t := range techCount {
		effort += techniqueEffort[t] * float64(grade.Uses[t])
		metrics["uses_"+techniqueNames[t]] = float64(grade.Uses[t])
	}
	metrics["logic_solved"] = solved
	metrics["hardest_technique"] = float64(grade.Hardest)
	metrics["logic_effort"] = effort
}

func shikakuActualElo(metrics difficulty.Metrics) difficulty.Elo {
	effort := 1.0
	if metrics["logic_solved"] == 1 {
		effort = normalizeShikakuMetric(math.Log(metrics["logic_effort"]), math.Log(shikakuMinEffort), math.Log(shikakuMaxEffort))
	}
	size := normalizeShikakuMetric(math.Sqrt(metrics["cells"]), 5, 12)
	score := shikakuSizeWeight*size + (1-shikakuSizeWeight)*effort
	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

const (
	shikakuSizeWeight   = 0.4
	shikakuMinEffort    = 0.5
	shikakuMaxEffort    = 22.0
	shikakuMinRectSize  = 4
	shikakuEloTolerance = 20
)

func shikakuCandidateCount(mode ShikakuMode, elo difficulty.Elo) int {
	largest := eloBands[len(eloBands)-1]
	scale := float64(largest.Width*largest.Height) / float64(mode.Width*mode.Height)
	return int(math.Round(float64(difficulty.CandidateCount(elo)) * max(1, scale)))
}

func normalizeShikakuMetric(value, low, high float64) float64 {
	if high <= low || value <= low {
		return 0
	}
	if value >= high {
		return 1
	}
	return (value - low) / (high - low)
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return generateShikakuElo(ctx, seed, elo, shikakuModesForElo(elo))
}

func shikakuModesForElo(elo difficulty.Elo) []ShikakuMode {
	n := len(eloBands)
	pos := difficulty.Score01(elo) * float64(n)
	band := difficulty.Band(elo, n)
	neighbor := band - 1
	if pos-float64(band) >= 0.5 {
		neighbor = band + 1
	}
	if neighbor < 0 || neighbor >= n {
		return []ShikakuMode{eloBands[band]}
	}
	return []ShikakuMode{eloBands[band], eloBands[neighbor]}
}
