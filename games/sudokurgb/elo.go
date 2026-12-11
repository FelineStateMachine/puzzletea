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
	g, err := New(bestProvided)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return g, bestReport, nil
}

const (
	minProvided = 24
	maxProvided = 60
)

func providedCountForElo(elo difficulty.Elo) int {
	score := difficulty.Score01(elo)
	return max(maxProvided-int(math.Round(score*(maxProvided-minProvided))), minProvided)
}

// candidateProvidedOffset spreads candidates over nearby clue counts, 0, -2,
// +2, -4, +4 and so on, so the closest can absorb what the techniques add.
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

// techniqueWeight places each technique on a 0..1 difficulty scale. Puzzles
// the technique solver cannot finish score 1.
var techniqueWeight = [techCount]float64{
	techSingle:        0,
	techQuotaFill:     0.3,
	techQuotaLock:     0.6,
	techContradiction: 0.9,
}

// techniqueEffort is how much one use adds to a puzzle's reasoning load.
var techniqueEffort = [techCount]float64{
	techSingle:        0,
	techQuotaFill:     0.5,
	techQuotaLock:     1,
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

// sudokuRGBActualElo rates open cells, the hardest human technique the
// puzzle needs and the total reasoning effort, following Pelánek (2014).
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
