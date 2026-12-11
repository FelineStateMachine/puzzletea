package hitori

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

func (h HitoriMode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}
	if err := ctx.Err(); err != nil {
		return nil, difficulty.Report{}, err
	}

	rng := hitoriEloRNG(seed, elo)
	var best grid
	var bestReport difficulty.Report
	for candidate := range hitoriCandidateCount(h, elo) {
		puzzle, err := GenerateSeededContext(ctx, h.Size, h.BlackRatio, rng)
		if err != nil {
			if ctx.Err() == nil {
				return nil, difficulty.Report{}, err
			}
			if candidate == 0 {
				best = generateFastHitoriEloPuzzle(h, hitoriEloRNG(seed+"\x00fallback", elo))
				bestReport = hitoriDifficultyReport(elo, h, best, -1)
			}
			break
		}
		report := hitoriDifficultyReport(elo, h, puzzle, 1)
		if difficulty.BetterCandidate(report, bestReport, elo, candidate > 0) {
			best, bestReport = puzzle, report
		}
	}

	gamer, err := New(h, best)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return gamer, bestReport, nil
}

func hitoriEloRNG(seed string, elo difficulty.Elo) *rand.Rand {
	sum := sha256.Sum256([]byte("hitori\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

func generateFastHitoriEloPuzzle(mode HitoriMode, rng *rand.Rand) grid {
	baseGrid := generateLatinSquareSeeded(mode.Size, rng)
	mask := generateValidMaskSeeded(mode.Size, mode.BlackRatio, rng)
	return constructPuzzleSeeded(baseGrid, mask, rng)
}

func hitoriDifficultyReport(target difficulty.Elo, mode HitoriMode, puzzle grid, solutions int) difficulty.Report {
	size := len(puzzle)
	metrics := difficulty.Metrics{
		"size":           float64(size),
		"cells":          float64(size * size),
		"black_ratio":    mode.BlackRatio,
		"solution_count": float64(solutions),
	}
	addLogicMetrics(metrics, newLogicSolver(puzzle).gradeLogic())

	confidence := difficulty.ConfidenceHigh
	if solutions != 1 {
		confidence = difficulty.ConfidenceLow
	}
	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  hitoriActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

var techniqueEffort = [techCount]float64{
	techNeighbor:      0.05,
	techDuplicate:     0.05,
	techLone:          0.1,
	techSandwich:      0.3,
	techPair:          0.3,
	techConnectivity:  1,
	techContradiction: 3,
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

func hitoriActualElo(metrics difficulty.Metrics) difficulty.Elo {
	effort := 1.0
	if metrics["logic_solved"] == 1 {
		effort = hitoriNormalize(math.Log(metrics["logic_effort"]), math.Log(hitoriMinEffort), math.Log(hitoriMaxEffort))
	}
	score := hitoriSizeWeight*hitoriNormalize(metrics["size"], 5, 12) + (1-hitoriSizeWeight)*effort
	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

const (
	hitoriSizeWeight = 0.4
	hitoriMinEffort  = 2.2
	hitoriMaxEffort  = 15.0
)

func hitoriNormalize(value, low, high float64) float64 {
	if high <= low || value <= low {
		return 0
	}
	if value >= high {
		return 1
	}
	return (value - low) / (high - low)
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return eloBands[difficulty.Band(elo, len(eloBands))].generateElo(ctx, seed, elo)
}

func hitoriCandidateCount(h HitoriMode, elo difficulty.Elo) int {
	largest := eloBands[len(eloBands)-1].Size
	scale := float64(largest*largest) / float64(h.Size*h.Size)
	return int(math.Round(float64(difficulty.CandidateCount(elo)) * max(1, scale)))
}
