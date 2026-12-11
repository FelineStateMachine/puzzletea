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

// hitoriDifficultyReport grades puzzle with the technique solver. solutions
// is 1 for a puzzle the generator proved unique, or -1 for the unchecked
// fallback puzzle.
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

// techniqueEffort is how much one filled cell adds to a puzzle's reasoning
// load. The direct rules are near free; pattern spotting costs more, and a
// contradiction is a whole chain of trial reasoning for one cell.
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

// hitoriActualElo rates a puzzle by its size and the log-scaled reasoning
// effort the technique solver spent on it, the technique-based grading
// Sudoku uses (Pelánek 2014). A puzzle the techniques cannot finish rates
// as the most effort.
func hitoriActualElo(metrics difficulty.Metrics) difficulty.Elo {
	effort := 1.0
	if metrics["logic_solved"] == 1 {
		effort = hitoriNormalize(math.Log(metrics["logic_effort"]), math.Log(hitoriMinEffort), math.Log(hitoriMaxEffort))
	}
	score := hitoriSizeWeight*hitoriNormalize(metrics["size"], 5, 12) + (1-hitoriSizeWeight)*effort
	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

const (
	// hitoriSizeWeight is the share of the rating that grid size alone sets.
	hitoriSizeWeight = 0.4
	// hitoriMinEffort is the reasoning effort of the easiest 5x5 puzzles.
	hitoriMinEffort = 2.2
	// hitoriMaxEffort is the reasoning effort of the hardest 12x12 puzzles.
	hitoriMaxEffort = 15.0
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

// hitoriCandidateCount is how many puzzles generateElo builds for one
// request. Effort varies in coarse steps on small grids, and small grids
// are cheap to build, so each band builds about as many cells as the
// largest band does: a 5x5 request builds almost six times as many
// candidates as a 12x12 one.
func hitoriCandidateCount(h HitoriMode, elo difficulty.Elo) int {
	largest := eloBands[len(eloBands)-1].Size
	scale := float64(largest*largest) / float64(h.Size*h.Size)
	return int(math.Round(float64(difficulty.CandidateCount(elo)) * max(1, scale)))
}
