package sudoku

import (
	"context"
	"math"
	"math/rand/v2"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

type eloSolveStats struct {
	Nodes    int
	Branches int
	MaxDepth int
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	provided, report, err := difficulty.SelectBestCandidate(ctx, difficulty.CandidateSearch[[]cell]{
		Target: elo,
		Count:  difficulty.CandidateCount(elo),
		Build: func(candidate int) ([]cell, difficulty.Report, error) {
			provided := digTowardElo(elo, difficulty.EloRNG("sudoku", difficulty.CandidateSeed(seed, candidate), elo))
			return provided, scoreSudokuElo(elo, provided), nil
		},
		// With Elo this continuous, a near miss rarely improves with more digs.
		Done: func(best difficulty.Report, _ int) bool {
			return difficulty.Within(best, elo, doneTolerance)
		},
	})
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	g, err := New(provided)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return g, report, nil
}

const floorSlack = 4

func providedCountForElo(elo difficulty.Elo) int {
	score := difficulty.Score01(elo)
	return max(45-floorSlack-int(math.Round(score*28)), 17)
}

// digTowardElo digs one puzzle and keeps the point of the dig whose Elo
// lands closest to target. A removal can move the Elo a long way, most of all
// the one that first leaves logic stuck, so a removal that overshoots by more
// than overshootSlack is undone and other cells are tried, up to
// maxOvershootTries times.
func digTowardElo(target difficulty.Elo, rng *rand.Rand) []cell {
	floor := providedCountForElo(target)
	var best grid
	bestDelta := difficulty.Elo(-1)
	tries := 0
	dug := digPuzzle(floor, techniqueCeiling(floor), rng, func(g *grid, grade logicGrade) digVerdict {
		elo := puzzleElo(g, grade)
		if delta := difficulty.AbsElo(elo - target); bestDelta < 0 || delta < bestDelta {
			best, bestDelta = *g, delta
		}
		switch {
		case elo < target:
			return digContinue
		case elo > target+overshootSlack && tries < maxOvershootTries:
			tries++
			return digUndo
		default:
			return digStop
		}
	})
	if bestDelta < 0 {
		best = dug
	}
	return providedCells(&best)
}

// doneTolerance ends the candidate search once a puzzle lands this close.
const doneTolerance = 10

const (
	overshootSlack    = 40
	maxOvershootTries = 8
)

// puzzleElo rates a dug puzzle from the grade its removal check already
// made. A kept puzzle is either solved by logic, or graded with every
// technique and unsolved, so only the latter needs a search.
func puzzleElo(g *grid, grade logicGrade) difficulty.Elo {
	if !grade.Solved {
		metrics, _ := sudokuMetrics(g, grade)
		return sudokuActualElo(metrics)
	}
	metrics := difficulty.Metrics{"unknown_count": float64(emptyCells(g))}
	addLogicMetrics(metrics, grade)
	return sudokuActualElo(metrics)
}

func emptyCells(g *grid) int {
	empty := 0
	for y := range gridSize {
		for x := range gridSize {
			if g[y][x].v == 0 {
				empty++
			}
		}
	}
	return empty
}

func scoreSudokuElo(target difficulty.Elo, provided []cell) difficulty.Report {
	g := newGrid(provided)
	metrics, solutions := sudokuMetrics(&g, gradeLogic(&g))

	confidence := difficulty.ConfidenceHigh
	if solutions != 1 {
		confidence = difficulty.ConfidenceLow
	}

	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  sudokuActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

func sudokuMetrics(g *grid, grade logicGrade) (difficulty.Metrics, int) {
	clues := cellCount - emptyCells(g)
	search := *g
	solutions, stats := countSolutionsWithEloStats(&search, 2)
	metrics := difficulty.Metrics{
		"clue_count":     float64(clues),
		"unknown_count":  float64(gridSize*gridSize - clues),
		"solution_count": float64(solutions),
		"solver_nodes":   float64(stats.Nodes),
		"branches":       float64(stats.Branches),
		"max_depth":      float64(stats.MaxDepth),
	}
	addLogicMetrics(metrics, grade)
	return metrics, solutions
}

func countSolutionsWithEloStats(g *grid, limit int) (int, eloSolveStats) {
	if limit <= 0 {
		return 0, eloSolveStats{}
	}

	masks, ok := buildMasks(g)
	if !ok {
		return 0, eloSolveStats{}
	}

	var stats eloSolveStats
	count := countSolutionsRecWithEloStats(g, limit, &masks, 0, &stats)
	return count, stats
}

func countSolutionsRecWithEloStats(g *grid, limit int, masks *solverMasks, depth int, stats *eloSolveStats) int {
	if limit <= 0 {
		return 0
	}

	stats.Nodes++
	if depth > stats.MaxDepth {
		stats.MaxDepth = depth
	}

	x, y, candidateMask, found := findMostConstrainedEmptyCell(g, masks)
	if !found {
		return 1
	}
	if candidateMask == 0 {
		return 0
	}

	count := 0
	candidateCount := countCandidateBits(candidateMask)
	if candidateCount > 1 {
		stats.Branches++
	}
	for val := 1; val <= gridSize; val++ {
		bit := valueBit(val)
		if candidateMask&bit == 0 {
			continue
		}

		placeValue(g, masks, val, x, y)
		count += countSolutionsRecWithEloStats(g, limit-count, masks, depth+1, stats)
		clearValue(g, masks, val, x, y)
		if count >= limit {
			return count
		}
	}
	return count
}

var techniqueWeight = [techCount]float64{
	techHiddenSingle:     0,
	techNakedSingle:      0.2,
	techLockedCandidates: 0.45,
	techNakedPair:        0.55,
	techHiddenPair:       0.6,
	techNakedTriple:      0.7,
	techHiddenTriple:     0.75,
	techXWing:            0.85,
}

func addLogicMetrics(metrics difficulty.Metrics, grade logicGrade) {
	solved := 0.0
	if grade.Solved {
		solved = 1
	}
	advanced := 0
	for t := techLockedCandidates; t < techCount; t++ {
		advanced += grade.Uses[t]
	}
	metrics["logic_solved"] = solved
	metrics["logic_steps"] = float64(grade.Steps)
	if grade.OptionSteps > 0 {
		metrics["single_share"] = grade.SingleShare / float64(grade.OptionSteps)
	}
	metrics["advanced_steps"] = float64(advanced)
	metrics["hardest_technique"] = float64(grade.Hardest)
	for t := range techCount {
		metrics["uses_"+techniqueNames[t]] = float64(grade.Uses[t])
	}
}

func sudokuActualElo(metrics difficulty.Metrics) difficulty.Elo {
	technique := 1.0
	if metrics["logic_solved"] == 1 && metrics["hardest_technique"] >= 0 {
		technique = techniqueWeight[int(metrics["hardest_technique"])]
	}
	search := 0.0
	if metrics["logic_solved"] != 1 {
		search = difficulty.Normalize(math.Log10(metrics["solver_nodes"]+1), 1.2, 4.0)
	}
	score := unknownWeight*difficulty.Normalize(metrics["unknown_count"], 36, 64) +
		scarcityWeight*singleScarcity(metrics) +
		0.30*technique +
		0.05*difficulty.Normalize(metrics["advanced_steps"], 0, 12) +
		0.05*search
	return difficulty.ClampElo(difficulty.Elo(math.Round(min(score, 1) * float64(difficulty.SoftCapElo))))
}

// Pelánek (2014) finds the clue count a weak predictor of solving time
// (r = 0.25) next to how many simple steps are open at once (r = 0.67), so
// the clue count carries only part of the weight.
const (
	unknownWeight  = 0.6
	scarcityWeight = 0.4
)

// singleScarcity is 0 when most open cells can be filled by a single and 1
// when almost none can, on a log scale: a share of 0.7 is easy, 0.05 hard.
func singleScarcity(metrics difficulty.Metrics) float64 {
	share, ok := metrics["single_share"]
	if !ok || share <= 0 {
		return 1
	}
	return difficulty.Normalize(-math.Log10(share), 0.15, 1.3)
}
