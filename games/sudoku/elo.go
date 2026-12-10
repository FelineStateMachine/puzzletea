package sudoku

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

var _ game.EloSpawner = SudokuMode{}

type eloSolveStats struct {
	Nodes    int
	Branches int
	MaxDepth int
}

func (s SudokuMode) SpawnElo(seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	mode := sudokuModeForElo(s, elo)
	var bestProvided []cell
	var bestReport difficulty.Report
	haveBest := false
	for candidate := range difficulty.CandidateCount(elo) {
		provided := GenerateProvidedCellsSeeded(mode, sudokuEloRNG(sudokuCandidateSeed(seed, candidate), elo))
		report := scoreSudokuElo(elo, provided)
		if difficulty.BetterCandidate(report, bestReport, elo, haveBest) {
			bestProvided = provided
			bestReport = report
			haveBest = true
		}
	}
	g, err := New(mode, bestProvided)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return g, bestReport, nil
}

func sudokuModeForElo(base SudokuMode, elo difficulty.Elo) SudokuMode {
	score := difficulty.Score01(elo)
	provided := 45 - int(math.Round(score*28))
	if provided < 17 {
		provided = 17
	}
	mode := base
	mode.ProvidedCount = provided
	return mode
}

func sudokuEloRNG(seed string, elo difficulty.Elo) *rand.Rand {
	sum := sha256.Sum256([]byte("sudoku\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

func sudokuCandidateSeed(seed string, candidate int) string {
	if candidate == 0 {
		return seed
	}
	return seed + "\x00candidate:" + strconv.Itoa(candidate)
}

func scoreSudokuElo(target difficulty.Elo, provided []cell) difficulty.Report {
	g := newGrid(provided)
	solutions, stats := countSolutionsWithEloStats(&g, 2)
	metrics := difficulty.Metrics{
		"clue_count":     float64(len(provided)),
		"unknown_count":  float64(gridSize*gridSize - len(provided)),
		"solution_count": float64(solutions),
		"solver_nodes":   float64(stats.Nodes),
		"branches":       float64(stats.Branches),
		"max_depth":      float64(stats.MaxDepth),
	}
	addLogicMetrics(metrics, gradeLogic(&g))

	actual := sudokuActualElo(metrics)
	confidence := difficulty.ConfidenceHigh
	if solutions != 1 {
		confidence = difficulty.ConfidenceLow
	}

	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  actual,
		Confidence: confidence,
		Metrics:    metrics,
	}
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

// techniqueWeight places each technique on a 0..1 difficulty scale. Puzzles
// the technique solver cannot finish score 1.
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
	metrics["advanced_steps"] = float64(advanced)
	metrics["hardest_technique"] = float64(grade.Hardest)
	for t := range techCount {
		metrics["uses_"+techniqueNames[t]] = float64(grade.Uses[t])
	}
}

// sudokuActualElo rates a puzzle mainly by the hardest human technique it
// needs and how often advanced techniques recur, following Pelánek (2014).
// Puzzles that need search fall back on backtracking effort.
func sudokuActualElo(metrics difficulty.Metrics) difficulty.Elo {
	technique := 1.0
	if metrics["logic_solved"] == 1 && metrics["hardest_technique"] >= 0 {
		technique = techniqueWeight[int(metrics["hardest_technique"])]
	}
	search := 0.0
	if metrics["logic_solved"] != 1 {
		search = normalizeSudokuMetric(math.Log10(metrics["solver_nodes"]+1), 1.2, 4.0)
	}
	score := normalizeSudokuMetric(metrics["unknown_count"], 36, 64) +
		0.30*technique +
		0.05*normalizeSudokuMetric(metrics["advanced_steps"], 0, 12) +
		0.05*search
	return difficulty.ClampElo(difficulty.Elo(math.Round(min(score, 1) * float64(difficulty.SoftCapElo))))
}

func normalizeSudokuMetric(value, low, high float64) float64 {
	if value <= low {
		return 0
	}
	if value >= high {
		return 1
	}
	return (value - low) / (high - low)
}
