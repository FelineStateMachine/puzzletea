package takuzuplus

import (
	"context"
	"math"
	"math/rand/v2"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/games/takuzu"
)

func (t TakuzuPlusMode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}
	if err := ctx.Err(); err != nil {
		return nil, difficulty.Report{}, err
	}

	target := takuzuPlusPrefilledForElo(t, elo)
	rng := difficulty.EloRNG("takuzuplus", seed, elo)
	var bestPuzzle grid
	var bestProvided [][]bool
	var bestRels relations
	var bestReport difficulty.Report
	for round := range takuzuPlusEloRounds {
		var roundComplete, roundPuzzle grid
		var roundProvided [][]bool
		var roundRels relations
		var roundReport difficulty.Report
		for i := range takuzuPlusEloCandidates {
			if err := ctx.Err(); err != nil {
				return nil, difficulty.Report{}, err
			}
			prefilled := target + takuzuPlusPrefilledSpread*(float64(i)/(takuzuPlusEloCandidates-1)-0.5)
			complete := generateCompleteSeeded(t.Size, rng)
			puzzle, provided, rels := generatePuzzleSeeded(complete, t.Size, prefilled, t.profile, rng)
			report := scoreTakuzuPlusElo(elo, puzzle, provided, rels, target)
			if difficulty.BetterCandidate(report, roundReport, elo, i > 0) {
				roundComplete, roundPuzzle, roundProvided, roundRels, roundReport = complete, puzzle, provided, rels, report
			}
		}
		roundReport = steerTakuzuPlusElo(roundComplete, roundPuzzle, roundProvided, roundRels, roundReport, target, rng)
		if puzzle, provided, report, ok := recarveTakuzuPlusElo(roundComplete, roundRels, roundReport, target, rng); ok &&
			difficulty.BetterCandidate(report, roundReport, elo, true) {
			roundPuzzle, roundProvided, roundReport = puzzle, provided, report
		}
		if difficulty.BetterCandidate(roundReport, bestReport, elo, round > 0) {
			bestPuzzle, bestProvided, bestRels, bestReport = roundPuzzle, roundProvided, roundRels, roundReport
		}
		if difficulty.Gap(bestReport, bestReport.TargetElo) <= takuzuPlusRoundTolerance {
			break
		}
	}

	gamer, err := takuzu.NewPlus(t.Size, bestPuzzle, bestProvided, bestRels)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return gamer, bestReport, nil
}

const (
	takuzuPlusEloCandidates = 6
	takuzuPlusEloRounds     = 4
)

const takuzuPlusPrefilledSpread = 0.08

const (
	takuzuPlusEloTolerance   = 20
	takuzuPlusRoundTolerance = 40
	takuzuPlusSteerSteps     = 24

	takuzuPlusMaxSteerDensity = 0.66
)

func steerTakuzuPlusElo(
	complete, puzzle grid,
	provided [][]bool,
	rels relations,
	report difficulty.Report,
	targetPrefilled float64,
	rng *rand.Rand,
) difficulty.Report {
	if report.Metrics["solution_count"] != 1 {
		return report
	}
	size := len(puzzle)
	solver, _ := takuzu.AcquirePairSolver(size, rels)
	defer solver.Release()
	cells := make([]cellPos, 0, size*size)
	for range takuzuPlusSteerSteps {
		gap := difficulty.Gap(report, report.TargetElo)
		if gap <= takuzuPlusEloTolerance {
			break
		}
		addClue := report.ActualElo > report.TargetElo
		if addClue && report.Metrics["clue_density"] >= takuzuPlusMaxSteerDensity {
			break
		}
		cells = cells[:0]
		for y := range size {
			for x := range size {
				if provided[y][x] != addClue {
					cells = append(cells, cellPos{x, y})
				}
			}
		}
		rng.Shuffle(len(cells), func(i, j int) { cells[i], cells[j] = cells[j], cells[i] })

		moved := false
		for _, p := range cells {
			if !addClue && flipHasSolution(solver, puzzle, p) {
				continue
			}
			setClue(complete, puzzle, provided, p, addClue)
			// A clue added to a unique puzzle keeps it unique, and a removal
			// that passed the check above leaves only the original solution.
			next := gradeTakuzuPlusElo(solver, report.TargetElo, puzzle, provided, rels, targetPrefilled, 1)
			if difficulty.Gap(next, next.TargetElo) < gap {
				report, moved = next, true
				break
			}
			setClue(complete, puzzle, provided, p, !addClue)
		}
		if !moved {
			break
		}
	}
	return report
}

// recarveTakuzuPlusElo handles a round that steering left off target because
// the hardest technique it needs is the wrong one: adding or removing single
// clues rarely swaps a duplicate-row step for line analysis without
// overshooting. It carves the same solution and signs again from full,
// keeping each removal only while the logic solver still finishes using
// techniques up to one step easier (or harder) than the round's hardest, and
// keeps the point of the carve closest to the target. Logic-solvable means
// unique.
func recarveTakuzuPlusElo(
	complete grid,
	rels relations,
	report difficulty.Report,
	targetPrefilled float64,
	rng *rand.Rand,
) (grid, [][]bool, difficulty.Report, bool) {
	if complete == nil || report.Metrics["solution_count"] != 1 ||
		difficulty.Gap(report, report.TargetElo) <= takuzuPlusRoundTolerance {
		return nil, nil, difficulty.Report{}, false
	}
	limit := int(report.Metrics["hardest_technique"]) + 1
	if report.ActualElo > report.TargetElo {
		limit -= 2
	}
	limit = min(max(limit, takuzuPlusMinRecarveTechnique), takuzuPlusMaxRecarveTechnique)

	size := len(complete)
	solver, _ := takuzu.AcquirePairSolver(size, rels)
	defer solver.Release()
	var bestPuzzle grid
	var bestProvided [][]bool
	var best difficulty.Report
	tries := takuzuPlusRecarveTries
	if limit == takuzuPlusMaxRecarveTechnique {
		tries = takuzuPlusRecarveContradictionTries
	}
	for i := range tries {
		puzzle, provided, next := carveTowardElo(solver, complete, rels, limit, report.TargetElo, targetPrefilled, rng)
		if difficulty.BetterCandidate(next, best, report.TargetElo, i > 0) {
			bestPuzzle, bestProvided, best = puzzle, provided, next
		}
		if difficulty.Gap(best, best.TargetElo) <= takuzuPlusEloTolerance {
			break
		}
	}
	return bestPuzzle, bestProvided, best, bestPuzzle != nil
}

const (
	takuzuPlusRecarveTries = 6
	// Contradiction carves probe every cell, so the top band tries fewer.
	takuzuPlusRecarveContradictionTries = 2

	// The recarve limits run from line analysis to contradiction, as
	// hardest_technique values.
	takuzuPlusMinRecarveTechnique = 4
	takuzuPlusMaxRecarveTechnique = 6
)

// carveTowardElo removes clues from a solved grid in random order, keeping
// each removal only while the logic solver still finishes using techniques no
// harder than limit, and returns the point of the carve closest to target.
// solver must already hold rels.
func carveTowardElo(
	solver *takuzu.PairSolver,
	complete grid,
	rels relations,
	limit int,
	target difficulty.Elo,
	targetPrefilled float64,
	rng *rand.Rand,
) (grid, [][]bool, difficulty.Report) {
	size := len(complete)
	puzzle := complete.clone()
	provided := make([][]bool, size)
	cells := make([]cellPos, 0, size*size)
	for y := range size {
		provided[y] = make([]bool, size)
		for x := range size {
			provided[y][x] = true
			cells = append(cells, cellPos{x, y})
		}
	}
	rng.Shuffle(len(cells), func(i, j int) { cells[i], cells[j] = cells[j], cells[i] })

	removed := cells[:0]
	var best difficulty.Report
	bestRemoved := 0
	for _, p := range cells {
		setClue(complete, puzzle, provided, p, false)
		if !solver.LogicSolves(puzzle, limit) {
			setClue(complete, puzzle, provided, p, true)
			continue
		}
		removed = append(removed, p)
		next := gradeTakuzuPlusElo(solver, target, puzzle, provided, rels, targetPrefilled, 1)
		if len(removed) == 1 || difficulty.Gap(next, target) < difficulty.Gap(best, target) {
			best, bestRemoved = next, len(removed)
		}
	}
	for _, p := range removed[bestRemoved:] {
		setClue(complete, puzzle, provided, p, true)
	}
	if bestRemoved == 0 {
		best = gradeTakuzuPlusElo(solver, target, puzzle, provided, rels, targetPrefilled, 1)
	}
	return puzzle, provided, best
}

func setClue(complete, puzzle grid, provided [][]bool, p cellPos, given bool) {
	provided[p.y][p.x] = given
	puzzle[p.y][p.x] = emptyCell
	if given {
		puzzle[p.y][p.x] = complete[p.y][p.x]
	}
}

func takuzuPlusPrefilledForElo(base TakuzuPlusMode, elo difficulty.Elo) float64 {
	bands := len(eloBands)
	pos := difficulty.Score01(elo)*float64(bands) - float64(difficulty.Band(elo, bands))
	return base.Prefilled + takuzuPlusBandDensitySpan*(0.5-pos)
}

const takuzuPlusBandDensitySpan = 0.10

func scoreTakuzuPlusElo(
	target difficulty.Elo,
	puzzle grid,
	provided [][]bool,
	rels relations,
	targetPrefilled float64,
) difficulty.Report {
	size := len(puzzle)
	solver, _ := takuzu.AcquirePairSolver(size, rels)
	defer solver.Release()
	return gradeTakuzuPlusElo(solver, target, puzzle, provided, rels, targetPrefilled, solver.Count(puzzle, 2))
}

// gradeTakuzuPlusElo scores a puzzle whose solution count, up to 2, is
// known. solver must already hold rels.
func gradeTakuzuPlusElo(
	solver *takuzu.PairSolver,
	target difficulty.Elo,
	puzzle grid,
	provided [][]bool,
	rels relations,
	targetPrefilled float64,
	solutions int,
) difficulty.Report {
	size := len(puzzle)
	relationMetrics := analyzeRelations(rels, provided, size)
	metrics := takuzuPlusDifficultyMetrics(puzzle, provided, rels, targetPrefilled, solutions, relationMetrics)
	solver.AddLogicMetrics(puzzle, metrics)
	confidence := difficulty.ConfidenceHigh
	if solutions != 1 {
		confidence = difficulty.ConfidenceLow
	}

	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  takuzuPlusActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

func takuzuPlusDifficultyMetrics(
	puzzle grid,
	provided [][]bool,
	rels relations,
	targetPrefilled float64,
	solutions int,
	relationMetrics relationMetrics,
) difficulty.Metrics {
	size := len(puzzle)
	cells := size * size
	clues := 0
	for y := range provided {
		for x := range provided[y] {
			if provided[y][x] {
				clues++
			}
		}
	}
	empties := cells - clues
	relationCount := rels.Count()

	return difficulty.Metrics{
		"size":               float64(size),
		"cells":              float64(cells),
		"clue_count":         float64(clues),
		"empty_count":        float64(empties),
		"clue_density":       difficulty.Ratio(clues, cells),
		"target_prefilled":   targetPrefilled,
		"solution_count":     float64(solutions),
		"relation_count":     float64(relationCount),
		"same_relations":     float64(relationMetrics.SameCount),
		"diff_relations":     float64(relationMetrics.DifferentCount),
		"horizontal_clues":   float64(relationMetrics.HorizontalCount),
		"vertical_clues":     float64(relationMetrics.VerticalCount),
		"occupied_regions":   float64(relationMetrics.OccupiedRegions),
		"min_relation_gap":   float64(minRelationGapMetric(relationMetrics)),
		"one_endpoint_clues": float64(relationMetrics.EndpointCounts[endpointOneProvided]),
	}
}

// minRelationGapMetric reports 0 when fewer than two relations exist, since
// MinExistingGap then holds an "unset" sentinel near math.MaxInt.
func minRelationGapMetric(m relationMetrics) int {
	if m.Total < 2 {
		return 0
	}
	return m.MinExistingGap
}

func takuzuPlusActualElo(metrics difficulty.Metrics) difficulty.Elo {
	technique, effort := takuzu.LogicDifficulty(metrics)
	score := 0.25*difficulty.Normalize(metrics["size"], 6, 14) +
		0.08*(1-difficulty.Normalize(metrics["clue_density"], 0.28, 0.52)) +
		0.10*technique +
		0.50*effort +
		0.04*difficulty.Normalize(metrics["relation_count"], 2, 18) +
		0.03*difficulty.Normalize(metrics["occupied_regions"], 1, 4)

	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return eloBands[difficulty.Band(elo, len(eloBands))].generateElo(ctx, seed, elo)
}
