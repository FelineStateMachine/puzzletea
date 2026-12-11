package rippleeffect

import (
	"context"
	"math"
	"math/rand/v2"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

func (m Mode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	rng := difficulty.EloRNG("rippleeffect", seed, elo)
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
		puzzle := l.carveTowardElo(m, elo, profile, rng)
		report := rippleEffectDifficultyReport(ctx, elo, puzzle)
		if difficulty.BetterCandidate(report, bestReport, elo, i > 0) {
			best, bestReport = puzzle, report
		}
		if bestReport.Confidence == difficulty.ConfidenceHigh && absElo(bestReport.ActualElo-elo) <= rippleEffectEloTolerance {
			break
		}
	}

	gamer, err := New(m, best)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return gamer, bestReport, nil
}

const (
	rippleEffectCarvesPerLayout = 2
	rippleEffectEloTolerance    = 15
	rippleEffectMaxReverts      = 3
)

// carveTowardElo digs the layout from the mode's GivenRatio toward its
// MinGivenRatio, grading the puzzle after every unique removal and keeping the
// step closest to target. A removal that overshoots the target is undone and
// the dig tries other cells, so one dig can settle between two coarse steps.
func (l layout) carveTowardElo(m Mode, target difficulty.Elo, profile generationProfile, rng *rand.Rand) Puzzle {
	ceiling := int(float64(m.Size*m.Size) * m.GivenRatio)
	var best grid
	bestDelta, reverts := -1, 0
	givens := removeClues(l.geo, l.solution, min(m.MinGivenRatio, m.GivenRatio), profile, rng, func(g grid, remaining int) (bool, bool) {
		if remaining > ceiling {
			return true, true
		}
		actual := givensElo(l.geo, g)
		if delta := absElo(actual - target); bestDelta < 0 || delta < bestDelta {
			best, bestDelta = cloneGrid(g), delta
		}
		switch {
		case actual > target+rippleEffectEloTolerance:
			reverts++
			return false, reverts < rippleEffectMaxReverts
		case actual >= target-rippleEffectEloTolerance:
			return true, false
		}
		return true, true
	})
	if bestDelta < 0 {
		best = givens
	}
	return Puzzle{
		Width:    l.geo.width,
		Height:   l.geo.height,
		Cages:    l.cages,
		Givens:   best,
		Solution: cloneGrid(l.solution),
	}
}

// givensElo rates givens from their logic grade alone, which is all
// rippleEffectActualElo reads.
func givensElo(geo *geometry, givens grid) difficulty.Elo {
	metrics := difficulty.Metrics{}
	addLogicMetrics(metrics, gradeLogic(geo, givens))
	return rippleEffectActualElo(metrics)
}

func absElo(e difficulty.Elo) int {
	return int(max(e, -e))
}

func rippleEffectCandidateCount(m Mode, elo difficulty.Elo) int {
	largest := eloBands[len(eloBands)-1].Size
	scale := float64(largest*largest) / float64(m.Size*m.Size)
	return int(math.Round(float64(difficulty.CandidateCount(elo)) * min(3, max(1, scale))))
}

func rippleEffectDifficultyReport(ctx context.Context, target difficulty.Elo, puzzle Puzzle) difficulty.Report {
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

	metrics := rippleEffectDifficultyMetrics(puzzle)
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

func rippleEffectDifficultyMetrics(puzzle Puzzle) difficulty.Metrics {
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
		"avg_cage_size":   difficulty.Ratio(totalCageSize, cageCount),
		"singleton_cages": float64(singletons),
		"given_count":     float64(givens),
		"empty_count":     float64(cells - givens),
		"given_density":   difficulty.Ratio(givens, cells),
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
			frac := difficulty.Normalize(effort, math.Log(knots[i-1]), high)
			return difficulty.ClampElo(difficulty.Elo(math.Round((float64(i-1) + frac) * step)))
		}
	}
	return difficulty.SoftCapElo
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return eloBands[difficulty.Band(elo, len(eloBands))].generateElo(ctx, seed, elo)
}
