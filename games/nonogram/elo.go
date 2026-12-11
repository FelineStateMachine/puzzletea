package nonogram

import (
	"context"
	"errors"
	"math"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

func (n NonogramMode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	mode := nonogramModeForElo(n, elo)
	var bestGrid grid
	var bestHints Hints
	var bestReport difficulty.Report
	haveBest := false
	density, step := mode.Density, nonogramDensityStep
	for candidate := range nonogramMaxCandidates {
		if haveBest && bestReport.Confidence == difficulty.ConfidenceHigh && absElo(bestReport.ActualElo-elo) <= nonogramTolerance {
			break
		}
		if err := ctx.Err(); err != nil {
			return nil, difficulty.Report{}, err
		}
		candidateSeed := difficulty.CandidateSeed(seed, candidate)
		candidateMode := mode
		candidateMode.Density = density
		g, hints, grade := generateLineSolvableContext(ctx, candidateMode, difficulty.EloRNG("nonogram", candidateSeed, elo))
		if len(hints.rows) == 0 || len(hints.cols) == 0 {
			continue
		}
		report := nonogramDifficultyReport(ctx, elo, candidateMode, hints, grade)
		density = steerDensity(density, step, report.ActualElo, elo)
		step *= nonogramStepDecay
		if haveBest && grade.Solved != (bestReport.Confidence == difficulty.ConfidenceHigh) {
			if grade.Solved {
				bestGrid, bestHints, bestReport = g, hints, report
			}
			continue
		}
		if difficulty.BetterCandidate(report, bestReport, elo, haveBest) {
			bestGrid = g
			bestHints = hints
			bestReport = report
			haveBest = true
		}
	}
	if !haveBest {
		if err := ctx.Err(); err != nil {
			return nil, difficulty.Report{}, err
		}
		return nil, difficulty.Report{}, errors.New("unable to generate Elo nonogram")
	}

	if bestReport.Confidence == difficulty.ConfidenceHigh {
		bestHints, bestReport = refineNonogram(ctx, seed, elo, mode, bestGrid, bestHints, bestReport)
	}

	gamer, err := New(mode, bestHints)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return gamer, bestReport, nil
}

// refineNonogram walks from the closest candidate by single-cell flips,
// keeping a flip only when the puzzle stays line solvable and its Elo moves
// closer to the target. Neighboring images grade alike, so this closes the
// last gap that independent random draws leave at the top bands.
func refineNonogram(ctx context.Context, seed string, elo difficulty.Elo, mode NonogramMode, g grid, hints Hints, report difficulty.Report) (Hints, difficulty.Report) {
	if g == nil {
		return hints, report
	}
	rng := difficulty.EloRNG("nonogram-refine", seed, elo)
	for range nonogramRefineSteps {
		if absElo(report.ActualElo-elo) <= nonogramTolerance || ctx.Err() != nil {
			break
		}
		y, x := rng.IntN(mode.Height), rng.IntN(mode.Width)
		prev := g[y][x]
		g[y][x] = flipTile(prev)
		next := generateTomography(g)
		if isValidPuzzle(next, mode.Height, mode.Width) {
			if grade := gradeLineSolve(next, mode.Width, mode.Height); grade.Solved {
				r := nonogramDifficultyReport(ctx, elo, mode, next, grade)
				if absElo(r.ActualElo-elo) < absElo(report.ActualElo-elo) {
					r.Metrics["target_density"] = report.Metrics["target_density"]
					hints, report = next, r
					continue
				}
			}
		}
		g[y][x] = prev
	}
	return hints, report
}

func flipTile(t rune) rune {
	if t == filledTile {
		return emptyTile
	}
	return filledTile
}

func nonogramModeForElo(base NonogramMode, elo difficulty.Elo) NonogramMode {
	n := float64(len(eloBands))
	pos := difficulty.Score01(elo)*n - float64(difficulty.Band(elo, len(eloBands)))
	mode := base
	mode.Density = nonogramEasyDensity - math.Min(1, math.Max(0, pos))*nonogramDensitySpan
	return mode
}

func absElo(e difficulty.Elo) difficulty.Elo {
	if e < 0 {
		return -e
	}
	return e
}

func steerDensity(density, step float64, actual, target difficulty.Elo) float64 {
	switch {
	case actual < target:
		density -= step
	case actual > target:
		density += step
	}
	return math.Min(nonogramMaxDensity, math.Max(nonogramMinDensity, density))
}

const (
	nonogramEasyDensity   = 0.70
	nonogramDensitySpan   = 0.25
	nonogramDensityStep   = 0.08
	nonogramStepDecay     = 0.7
	nonogramMinDensity    = 0.30
	nonogramMaxDensity    = 0.85
	nonogramMaxCandidates = 8
	nonogramTolerance     = 15
	nonogramRefineSteps   = 40
)

func nonogramDifficultyReport(ctx context.Context, target difficulty.Elo, mode NonogramMode, hints Hints, grade lineGrade) difficulty.Report {
	metrics := nonogramDifficultyMetrics(mode, hints)
	solved := 0.0
	confidence := difficulty.ConfidenceLow
	if grade.Solved {
		solved = 1
		confidence = difficulty.ConfidenceHigh
	}
	metrics["line_solvable"] = solved
	metrics["line_rounds"] = float64(grade.Rounds)
	logic := gradeLogic(hints, mode.Width, mode.Height)
	addLogicMetrics(metrics, logic)
	if logic.Solved {
		metrics["solution_count"] = 1
	} else {
		metrics["solution_count"] = float64(countSolutions(hints, mode.Width, mode.Height, 2, ctx))
	}
	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  nonogramActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

var techniqueEffort = [techCount]float64{
	techOverlap: 1,
	techLine:    3,
	techProbe:   12,
}

func addLogicMetrics(metrics difficulty.Metrics, grade logicGrade) {
	solved := 0.0
	if grade.Solved {
		solved = 1
	}
	effort := 0.0
	for t := range techCount {
		effort += techniqueEffort[t] * float64(grade.Lines[t])
		metrics["uses_"+techniqueNames[t]] = float64(grade.Lines[t])
	}
	metrics["logic_solved"] = solved
	metrics["hardest_technique"] = float64(grade.Hardest)
	metrics["logic_rounds"] = float64(grade.Rounds)
	metrics["logic_effort"] = effort
}

func nonogramDifficultyMetrics(mode NonogramMode, hints Hints) difficulty.Metrics {
	cells := mode.Width * mode.Height
	filled := 0
	rowRuns := 0
	colRuns := 0
	rowPossibilities := 0
	colPossibilities := 0
	maxLinePossibilities := 0

	for _, row := range hints.rows {
		filled += hintSum(row)
		rowRuns += nonzeroHintCount(row)
		possibilities := countLinePossibilities(mode.Width, row)
		rowPossibilities += possibilities
		maxLinePossibilities = max(maxLinePossibilities, possibilities)
	}
	for _, col := range hints.cols {
		colRuns += nonzeroHintCount(col)
		possibilities := countLinePossibilities(mode.Height, col)
		colPossibilities += possibilities
		maxLinePossibilities = max(maxLinePossibilities, possibilities)
	}

	totalLines := len(hints.rows) + len(hints.cols)
	totalPossibilities := rowPossibilities + colPossibilities
	return difficulty.Metrics{
		"width":                  float64(mode.Width),
		"height":                 float64(mode.Height),
		"cells":                  float64(cells),
		"density":                difficulty.Ratio(filled, cells),
		"target_density":         mode.Density,
		"row_runs":               float64(rowRuns),
		"col_runs":               float64(colRuns),
		"total_runs":             float64(rowRuns + colRuns),
		"avg_runs_per_line":      difficulty.Ratio(rowRuns+colRuns, totalLines),
		"line_possibilities":     float64(totalPossibilities),
		"avg_line_possibilities": difficulty.Ratio(totalPossibilities, totalLines),
		"max_line_possibilities": float64(maxLinePossibilities),
	}
}

func nonogramActualElo(metrics difficulty.Metrics) difficulty.Elo {
	score := 1.0
	if metrics["logic_solved"] == 1 {
		effort := difficulty.Normalize(math.Log(metrics["logic_effort"]), math.Log(nonogramMinEffort), math.Log(nonogramMaxEffort))
		depth := difficulty.Normalize(metrics["logic_rounds"], 2, nonogramMaxRounds)
		score = nonogramEffortWeight*effort + (1-nonogramEffortWeight)*depth
	}
	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

const (
	nonogramEffortWeight = 0.75
	nonogramMinEffort    = 10.0
	nonogramMaxEffort    = 180.0
	nonogramMaxRounds    = 12.0
)

func hintSum(hint []int) int {
	total := 0
	for _, v := range hint {
		total += v
	}
	return total
}

func nonzeroHintCount(hint []int) int {
	if len(hint) == 1 && hint[0] == 0 {
		return 0
	}
	return len(hint)
}

func countLinePossibilities(n int, hint []int) int {
	if len(hint) == 0 || (len(hint) == 1 && hint[0] == 0) {
		return 1
	}
	k := len(hint)
	free := n - (hintSum(hint) + k - 1)
	if free < 0 {
		return 0
	}
	count := 1
	for i := 1; i <= k; i++ {
		count = count * (free + i) / i
	}
	return count
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return eloBands[difficulty.Band(elo, len(eloBands))].generateElo(ctx, seed, elo)
}
