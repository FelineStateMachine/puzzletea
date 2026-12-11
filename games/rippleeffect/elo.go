package rippleeffect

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

func (m Mode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	rng := rippleEffectEloRNG(seed, elo)
	lo, hi := min(m.MinGivenRatio, m.GivenRatio), m.GivenRatio
	profile := m.profile.withDefaults(m.MaxCage)
	var l layout
	var best Puzzle
	var bestReport difficulty.Report
	for i := range rippleEffectCandidateCount(m, elo) {
		if err := ctx.Err(); err != nil {
			return nil, difficulty.Report{}, err
		}
		if i%rippleEffectCarvesPerLayout == 0 {
			next, err := m.generateLayout(rng)
			if err != nil {
				return nil, difficulty.Report{}, err
			}
			l = next
		}
		ratio := (lo + hi) / 2
		puzzle := l.carve(ratio, profile, rng)
		report := rippleEffectDifficultyReport(ctx, elo, ratio, puzzle)
		if difficulty.BetterCandidate(report, bestReport, elo, i > 0) {
			best, bestReport = puzzle, report
		}
		if report.ActualElo < elo {
			hi = ratio
		} else {
			lo = ratio
		}
	}

	gamer, err := New(m, best)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return gamer, bestReport, nil
}

const rippleEffectCarvesPerLayout = 2

func rippleEffectCandidateCount(m Mode, elo difficulty.Elo) int {
	largest := eloBands[len(eloBands)-1].Size
	scale := float64(largest*largest) / float64(m.Size*m.Size)
	return int(math.Round(float64(difficulty.CandidateCount(elo)) * min(3, max(1, scale))))
}

func rippleEffectEloRNG(seed string, elo difficulty.Elo) *rand.Rand {
	sum := sha256.Sum256([]byte("rippleeffect\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

func rippleEffectDifficultyReport(ctx context.Context, target difficulty.Elo, ratio float64, puzzle Puzzle) difficulty.Report {
	geo, err := buildGeometry(puzzle.Width, puzzle.Height, puzzle.Cages)
	if err != nil {
		return difficulty.Report{
			TargetElo:  target,
			ActualElo:  difficulty.SoftCapElo,
			Confidence: difficulty.ConfidenceLow,
			Metrics: difficulty.Metrics{
				"width":  float64(puzzle.Width),
				"height": float64(puzzle.Height),
			},
		}
	}

	metrics := rippleEffectDifficultyMetrics(puzzle, ratio)
	grade := gradeLogic(geo, puzzle.Givens)
	addLogicMetrics(metrics, grade)
	confidence := difficulty.ConfidenceHigh
	if grade.Solved {
		metrics["solution_count"] = 1
	} else {
		solutions := countSolutionsContext(ctx, geo, puzzle.Givens, 2)
		metrics["solution_count"] = float64(solutions)
		if solutions < 0 {
			confidence = difficulty.ConfidenceLow
			metrics["solver_limited"] = 1
		} else if solutions != 1 {
			confidence = difficulty.ConfidenceLow
		}
	}

	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  rippleEffectActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

var techniqueEffort = [techCount]float64{
	techNakedSingle:   0.1,
	techHiddenSingle:  0.2,
	techCageSubset:    0.6,
	techRippleReach:   0.6,
	techContradiction: 2,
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

func rippleEffectDifficultyMetrics(puzzle Puzzle, ratio float64) difficulty.Metrics {
	cells := puzzle.Width * puzzle.Height
	givens := countFilledCells(puzzle.Givens)
	cageCount := len(puzzle.Cages)
	singletons := 0
	maxCageSize := 0
	totalCageSize := 0
	for _, cage := range puzzle.Cages {
		size := len(cage.Cells)
		if size == 1 {
			singletons++
		}
		maxCageSize = max(maxCageSize, size)
		totalCageSize += size
	}

	return difficulty.Metrics{
		"width":           float64(puzzle.Width),
		"height":          float64(puzzle.Height),
		"cells":           float64(cells),
		"actual_max_cage": float64(maxCageSize),
		"cage_count":      float64(cageCount),
		"avg_cage_size":   rippleEffectRatio(totalCageSize, cageCount),
		"singleton_cages": float64(singletons),
		"given_count":     float64(givens),
		"empty_count":     float64(cells - givens),
		"given_density":   rippleEffectRatio(givens, cells),
		"given_ratio":     ratio,
	}
}

func countFilledCells(g grid) int {
	count := 0
	for y := range g {
		for x := range g[y] {
			if g[y][x] != 0 {
				count++
			}
		}
	}
	return count
}

var rippleEffectEffortKnots = [...]float64{0.9, 1.8, 3.5, 6, 11, 30}

func rippleEffectActualElo(metrics difficulty.Metrics) difficulty.Elo {
	if metrics["logic_solved"] != 1 {
		return difficulty.SoftCapElo
	}
	knots := rippleEffectEffortKnots
	step := float64(difficulty.SoftCapElo) / float64(len(knots)-1)
	effort := math.Log(max(metrics["logic_effort"], knots[0]))
	for i := 1; i < len(knots); i++ {
		if high := math.Log(knots[i]); effort <= high || i == len(knots)-1 {
			frac := rippleEffectNormalize(effort, math.Log(knots[i-1]), high)
			return difficulty.ClampElo(difficulty.Elo(math.Round((float64(i-1) + frac) * step)))
		}
	}
	return difficulty.SoftCapElo
}

func rippleEffectRatio(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

func rippleEffectNormalize(value, low, high float64) float64 {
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
