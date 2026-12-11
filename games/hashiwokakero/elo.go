package hashiwokakero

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

func (h HashiMode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return generateHashiElo(ctx, seed, elo, []HashiMode{h})
}

func generateHashiElo(_ context.Context, seed string, elo difficulty.Elo, modes []HashiMode) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	var bestMode HashiMode
	var bestPuzzle Puzzle
	var bestReport difficulty.Report
	haveBest := false
	var lastErr error
	candidate := 0
	for _, mode := range modes {
		for range difficulty.CandidateCount(elo) {
			rng := hashiEloRNG(hashiCandidateSeed(seed, candidate), elo)
			candidate++
			puzzle, err := GeneratePuzzleSeeded(mode, rng)
			if err != nil {
				lastErr = err
				continue
			}
			report := hashiDifficultyReport(elo, puzzle)
			if difficulty.BetterCandidate(report, bestReport, elo, haveBest) {
				bestMode, bestPuzzle, bestReport = mode, puzzle, report
				haveBest = true
			}
			if hashiCloseEnough(bestReport, elo) {
				return New(bestMode, bestPuzzle), bestReport, nil
			}
		}
	}
	if !haveBest {
		if lastErr == nil {
			lastErr = errors.New("unable to generate Elo hashi")
		}
		return nil, difficulty.Report{}, lastErr
	}
	return New(bestMode, bestPuzzle), bestReport, nil
}

func hashiCloseEnough(report difficulty.Report, elo difficulty.Elo) bool {
	delta := report.ActualElo - elo
	return report.Confidence == difficulty.ConfidenceHigh && delta >= -hashiEloTolerance && delta <= hashiEloTolerance
}

func hashiEloRNG(seed string, elo difficulty.Elo) *rand.Rand {
	gameID := string(Definition.ID)
	if gameID == "" {
		gameID = "hashiwokakero"
	}
	sum := sha256.Sum256([]byte(gameID + "\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

func hashiCandidateSeed(seed string, candidate int) string {
	if candidate == 0 {
		return seed
	}
	return seed + "\x00candidate:" + strconv.Itoa(candidate)
}

func hashiDifficultyReport(target difficulty.Elo, puzzle Puzzle) difficulty.Report {
	grade := gradeHashiLogic(puzzle)
	solutions := 1
	if !grade.Solved {
		solutions = countHashiSolutions(puzzle, 2)
	}
	metrics := hashiDifficultyMetrics(puzzle, solutions)
	addLogicMetrics(metrics, grade)
	confidence := difficulty.ConfidenceHigh
	if solutions != 1 {
		confidence = difficulty.ConfidenceLow
	}
	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  hashiActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

func hashiDifficultyMetrics(puzzle Puzzle, solutions int) difficulty.Metrics {
	cells := puzzle.Width * puzzle.Height
	islands := len(puzzle.Islands)
	totalRequired := 0
	maxRequired := 0
	for _, island := range puzzle.Islands {
		totalRequired += island.Required
		maxRequired = max(maxRequired, island.Required)
	}
	return difficulty.Metrics{
		"width":             float64(puzzle.Width),
		"height":            float64(puzzle.Height),
		"cells":             float64(cells),
		"islands":           float64(islands),
		"island_density":    hashiRatio(islands, cells),
		"total_required":    float64(totalRequired),
		"avg_required":      hashiRatio(totalRequired, islands),
		"max_required":      float64(maxRequired),
		"connectable_pairs": float64(len(connectableIslandPairs(&puzzle))),
		"solution_count":    float64(solutions),
	}
}

var techniqueEffort = [techCount]float64{
	techComplete:      0.25,
	techFull:          0.5,
	techLimit:         1,
	techIsolation:     4,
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

func hashiActualElo(metrics difficulty.Metrics) difficulty.Elo {
	effort := 1.0
	if metrics["logic_solved"] == 1 {
		effort = normalizeHashi(math.Log(metrics["logic_effort"]), math.Log(hashiMinEffort), math.Log(hashiMaxEffort))
	}
	size := normalizeHashi(math.Sqrt(metrics["cells"]), 7, 13)
	score := hashiSizeWeight*size + (1-hashiSizeWeight)*effort
	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

const (
	hashiSizeWeight   = 0.2
	hashiMinEffort    = 2.0
	hashiMaxEffort    = 150.0
	hashiEloTolerance = 20
)

func normalizeHashi(value, low, high float64) float64 {
	if high <= low || value <= low {
		return 0
	}
	if value >= high {
		return 1
	}
	return (value - low) / (high - low)
}

func hashiRatio(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return generateHashiElo(ctx, seed, elo, hashiModesForElo(elo))
}

func hashiModesForElo(elo difficulty.Elo) []HashiMode {
	n := len(eloBands)
	pos := difficulty.Score01(elo) * float64(n)
	band := difficulty.Band(elo, n)
	neighbor := band - 1
	if pos-float64(band) >= 0.5 {
		neighbor = band + 1
	}
	if neighbor < 0 || neighbor >= n {
		return []HashiMode{eloBands[band]}
	}
	return []HashiMode{eloBands[band], eloBands[neighbor]}
}
