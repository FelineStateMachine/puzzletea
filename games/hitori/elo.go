package hitori

import (
	"context"
	"math"
	"math/rand/v2"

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

	rng := difficulty.EloRNG("hitori", seed, elo)
	var best grid
	var bestReport difficulty.Report
	for candidate := range hitoriCandidateCount(h, elo) {
		puzzle, err := GenerateSeededContext(ctx, h.Size, h.BlackRatio, rng)
		if err != nil {
			if ctx.Err() == nil {
				return nil, difficulty.Report{}, err
			}
			if candidate == 0 {
				best = generateFastHitoriEloPuzzle(h, difficulty.EloRNG("hitori", seed+"\x00fallback", elo))
				bestReport = hitoriDifficultyReport(elo, h, best, -1)
			}
			break
		}
		report := hitoriDifficultyReport(elo, h, puzzle, 1)
		if difficulty.BetterCandidate(report, bestReport, elo, candidate > 0) {
			best, bestReport = puzzle, report
		}
		if difficulty.Within(bestReport, elo, hitoriDoneTolerance) {
			break
		}
	}

	gamer, err := New(h, best)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return gamer, bestReport, nil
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
	difficulty.AddLogicMetrics(metrics, grade.Solved, int(grade.Hardest), techniqueNames[:], grade.Uses[:], techniqueEffort[:])
}

func hitoriActualElo(metrics difficulty.Metrics) difficulty.Elo {
	effort := 1.0
	if metrics["logic_solved"] == 1 {
		effort = difficulty.Normalize(math.Log(metrics["logic_effort"]), math.Log(hitoriMinEffort), math.Log(hitoriMaxEffort))
	}
	score := hitoriSizeWeight*difficulty.Normalize(metrics["size"], 5, 12) + (1-hitoriSizeWeight)*effort
	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

// Hitori candidates come from an unsteered generator, so accuracy comes from
// drawing more of them; the search stops as soon as one lands this close.
const (
	hitoriCandidateFactor = 3
	hitoriDoneTolerance   = 10
)

const (
	hitoriSizeWeight = 0.4
	hitoriMinEffort  = 2.2
	hitoriMaxEffort  = 15.0
)

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return eloBands[difficulty.Band(elo, len(eloBands))].generateElo(ctx, seed, elo)
}

func hitoriCandidateCount(h HitoriMode, elo difficulty.Elo) int {
	largest := eloBands[len(eloBands)-1].Size
	scale := float64(largest*largest) / float64(h.Size*h.Size)
	return hitoriCandidateFactor * int(math.Round(float64(difficulty.CandidateCount(elo))*max(1, scale)))
}
