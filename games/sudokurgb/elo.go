package sudokurgb

import (
	"context"
	"math"
	"math/rand/v2"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

func spawnElo(_ context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	providedCount := providedCountForElo(elo)
	var best scoredPuzzle
	for candidate := range candidateCount {
		count := min(max(providedCount+candidateProvidedOffset(candidate), minProvided), maxProvided)
		dug := digPuzzle(count, difficulty.EloRNG("sudokurgb", difficulty.CandidateSeed(seed, candidate), elo))
		next := scoredPuzzle{dug, scoreDug(elo, dug.cells)}
		if difficulty.BetterCandidate(next.report, best.report, elo, candidate > 0) {
			best = next
		}
	}
	if eloGap(best.report, elo) > climbTolerance {
		best = climbTowardElo(elo, best, difficulty.EloRNG("sudokurgb", difficulty.CandidateSeed(seed, -1), elo))
	}
	g, err := New(best.cells)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return g, scoreSudokuRGBElo(elo, best.cells), nil
}

type scoredPuzzle struct {
	dugPuzzle
	report difficulty.Report
}

const (
	// candidateCount fresh digs seed the climb; past four, the climb's own
	// restarts find more per millisecond.
	candidateCount = 4
	climbSteps     = 500
	climbStall     = 80
	climbSlack     = 60
	climbTolerance = 30
)

// climbTowardElo walks from start, redigging to get harder or adding a clue
// to get easier, and keeps any move that lands within climbSlack of the
// current gap. After climbStall steps without a new best it restarts from a
// fresh dig, since the top of the scale is reached by few solution grids.
func climbTowardElo(target difficulty.Elo, start scoredPuzzle, rng *rand.Rand) scoredPuzzle {
	best, current := start, start
	stall := 0
	for range climbSteps {
		if eloGap(best.report, target) <= climbTolerance {
			break
		}
		if stall >= climbStall {
			dug := digPuzzle(providedCountForElo(target), rng)
			current = scoredPuzzle{dug, scoreDug(target, dug.cells)}
			stall = 0
		}
		var cells []cell
		if current.report.ActualElo > target {
			cells = addClue(current.cells, current.alts.solution, rng)
		} else {
			cells = redig(current.cells, min(len(current.cells), providedCountForElo(target)), current.alts, rng)
		}
		report := scoreDug(target, cells)
		stall++
		if eloGap(report, target) > eloGap(current.report, target)+climbSlack {
			continue
		}
		current.cells, current.report = cells, report
		if eloGap(report, target) < eloGap(best.report, target) {
			best = current
			stall = 0
		}
	}
	return best
}

func eloGap(report difficulty.Report, target difficulty.Elo) int {
	return abs(int(report.ActualElo) - int(target))
}

func redig(provided []cell, floor int, alts *altIndex, rng *rand.Rand) []cell {
	if len(provided) == 0 {
		return provided
	}
	solution := alts.solution
	g := newGrid(provided)
	for range 1 + rng.IntN(2) {
		c := provided[rng.IntN(len(provided))]
		g[c.y][c.x].v = 0
	}
	for unique := isUnique(&g, alts); !unique; {
		x, y := rng.IntN(gridSize), rng.IntN(gridSize)
		if g[y][x].v == 0 {
			g[y][x].v = solution[y][x].v
			unique = isUnique(&g, alts)
		}
	}
	positions := make([]pos, 0, cellCount)
	var empties emptyCounts
	filled := 0
	for y := range gridSize {
		for x := range gridSize {
			if g[y][x].v == 0 {
				empties.add(x, y)
				continue
			}
			positions = append(positions, pos{x: x, y: y})
			filled++
		}
	}
	rng.Shuffle(len(positions), func(i, j int) { positions[i], positions[j] = positions[j], positions[i] })
	digClues(&g, alts, positions, &empties, filled, floor, rng)
	return collectFilledCells(&g)
}

func addClue(provided []cell, solution *grid, rng *rand.Rand) []cell {
	if len(provided) >= cellCount {
		return provided
	}
	g := newGrid(provided)
	for {
		x, y := rng.IntN(gridSize), rng.IntN(gridSize)
		if g[y][x].v == 0 {
			g[y][x].v = solution[y][x].v
			return collectFilledCells(&g)
		}
	}
}

func isUnique(g *grid, alts *altIndex) bool {
	return !alts.unseparated(clueSet(g)) && countSolutions(g, 2) == 1
}

const (
	minProvided = 24
	maxProvided = 60
)

func providedCountForElo(elo difficulty.Elo) int {
	score := difficulty.Score01(elo)
	return max(maxProvided-int(math.Round(score*(maxProvided-minProvided))), minProvided)
}

func candidateProvidedOffset(candidate int) int {
	step := (candidate + 1) / 2
	if candidate%2 == 1 {
		return -step
	}
	return step
}

func scoreSudokuRGBElo(target difficulty.Elo, provided []cell) difficulty.Report {
	g := newGrid(provided)
	return scoreGrid(target, &g, len(provided), countSolutions(&g, 2))
}

// scoreDug rates a puzzle that digging already proved unique.
func scoreDug(target difficulty.Elo, provided []cell) difficulty.Report {
	g := newGrid(provided)
	return scoreGrid(target, &g, len(provided), 1)
}

func scoreGrid(target difficulty.Elo, g *grid, clues, solutions int) difficulty.Report {
	metrics := difficulty.Metrics{
		"clue_count":     float64(clues),
		"unknown_count":  float64(cellCount - clues),
		"solution_count": float64(solutions),
	}
	addLogicMetrics(metrics, gradeLogic(g))

	confidence := difficulty.ConfidenceHigh
	if solutions != 1 {
		confidence = difficulty.ConfidenceLow
	}

	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  sudokuRGBActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

var techniqueWeight = [techCount]float64{
	techSingle:            0,
	techQuotaFill:         0.3,
	techQuotaLock:         0.6,
	techContradiction:     0.9,
	techDeepContradiction: 1,
}

var techniqueEffort = [techCount]float64{
	techSingle:            0,
	techQuotaFill:         0.5,
	techQuotaLock:         1,
	techContradiction:     3,
	techDeepContradiction: 4,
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

func sudokuRGBActualElo(metrics difficulty.Metrics) difficulty.Elo {
	technique := 1.0
	if metrics["logic_solved"] == 1 {
		technique = 0
		if hardest := int(metrics["hardest_technique"]); hardest >= 0 {
			technique = techniqueWeight[hardest]
		}
	}
	score := 0.82*difficulty.Normalize(metrics["unknown_count"], 21, 57) +
		0.10*technique +
		0.08*difficulty.Normalize(math.Log1p(metrics["logic_effort"]), 0, math.Log1p(30))
	return difficulty.ClampElo(difficulty.Elo(math.Round(min(score, 1) * float64(difficulty.SoftCapElo))))
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
