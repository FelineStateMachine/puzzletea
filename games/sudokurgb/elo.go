package sudokurgb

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

func spawnElo(_ context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	providedCount := providedCountForElo(elo)
	var bestProvided []cell
	var bestReport difficulty.Report
	haveBest := false
	for candidate := range difficulty.CandidateCount(elo) {
		count := min(max(providedCount+candidateProvidedOffset(candidate), minProvided), maxProvided)
		provided := GenerateProvidedCellsSeeded(count, sudokuRGBEloRNG(sudokuRGBCandidateSeed(seed, candidate), elo))
		report := scoreSudokuRGBElo(elo, provided)
		if difficulty.BetterCandidate(report, bestReport, elo, haveBest) {
			bestProvided = provided
			bestReport = report
			haveBest = true
		}
	}
	if int(elo)-int(bestReport.ActualElo) > climbTolerance {
		bestProvided, bestReport = climbTowardElo(elo, bestProvided, bestReport, sudokuRGBEloRNG(sudokuRGBCandidateSeed(seed, -1), elo))
	}
	g, err := New(bestProvided)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return g, bestReport, nil
}

const (
	climbSteps     = 400
	climbSlack     = 60
	climbTolerance = 30
)

func climbTowardElo(target difficulty.Elo, provided []cell, report difficulty.Report, rng *rand.Rand) ([]cell, difficulty.Report) {
	solution := newGrid(provided)
	if !fillGridSeeded(&solution, rng) {
		return provided, report
	}
	best, bestReport := provided, report
	current := provided
	for range climbSteps {
		if int(target)-int(bestReport.ActualElo) <= climbTolerance {
			break
		}
		next := redig(current, min(len(current), providedCountForElo(target)), &solution, rng)
		nextReport := scoreSudokuRGBElo(target, next)
		if eloGap(nextReport, target) > eloGap(report, target)+climbSlack {
			continue
		}
		current, report = next, nextReport
		if eloGap(report, target) < eloGap(bestReport, target) {
			best, bestReport = current, report
		}
	}
	return best, bestReport
}

func eloGap(report difficulty.Report, target difficulty.Elo) int {
	return abs(int(report.ActualElo) - int(target))
}

func redig(provided []cell, floor int, solution *grid, rng *rand.Rand) []cell {
	g := newGrid(provided)
	for range 1 + rng.IntN(3) {
		c := provided[rng.IntN(len(provided))]
		g[c.y][c.x].v = 0
	}
	for countSolutions(&g, 2) != 1 {
		x, y := rng.IntN(gridSize), rng.IntN(gridSize)
		g[y][x].v = solution[y][x].v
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
	digClues(&g, positions, &empties, filled, floor, rng)
	return collectFilledCells(&g)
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
	step := 2 * ((candidate + 1) / 2)
	if candidate%2 == 1 {
		return -step
	}
	return step
}

func sudokuRGBEloRNG(seed string, elo difficulty.Elo) *rand.Rand {
	sum := sha256.Sum256([]byte("sudokurgb\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

func sudokuRGBCandidateSeed(seed string, candidate int) string {
	if candidate == 0 {
		return seed
	}
	return seed + "\x00candidate:" + strconv.Itoa(candidate)
}

func scoreSudokuRGBElo(target difficulty.Elo, provided []cell) difficulty.Report {
	g := newGrid(provided)
	solutions := countSolutions(&g, 2)
	metrics := difficulty.Metrics{
		"clue_count":     float64(len(provided)),
		"unknown_count":  float64(gridSize*gridSize - len(provided)),
		"solution_count": float64(solutions),
	}
	addLogicMetrics(metrics, gradeLogic(&g))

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
	score := 0.82*normalizeSudokuRGBMetric(metrics["unknown_count"], 21, 57) +
		0.10*technique +
		0.08*normalizeSudokuRGBMetric(math.Log1p(metrics["logic_effort"]), 0, math.Log1p(30))
	return difficulty.ClampElo(difficulty.Elo(math.Round(min(score, 1) * float64(difficulty.SoftCapElo))))
}

func normalizeSudokuRGBMetric(value, low, high float64) float64 {
	if value <= low {
		return 0
	}
	if value >= high {
		return 1
	}
	return (value - low) / (high - low)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
