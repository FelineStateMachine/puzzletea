package takuzu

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

func (t TakuzuMode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}
	if err := ctx.Err(); err != nil {
		return nil, difficulty.Report{}, err
	}

	target := takuzuPrefilledForElo(t, elo)
	rng := takuzuEloRNG(seed, elo)
	var bestComplete, bestPuzzle [][]rune
	var bestProvided [][]bool
	var bestReport difficulty.Report
	for i := range takuzuEloCandidates {
		if err := ctx.Err(); err != nil {
			return nil, difficulty.Report{}, err
		}
		prefilled := target + takuzuPrefilledSpread*(float64(i)/(takuzuEloCandidates-1)-0.5)
		complete := GenerateCompleteGridSeeded(t.Size, rng)
		puzzle, provided := GeneratePuzzleFromCompleteSeeded(complete, t.Size, prefilled, rng)
		report := scoreTakuzuElo(elo, puzzle, provided, target)
		if difficulty.BetterCandidate(report, bestReport, elo, i > 0) {
			bestComplete, bestPuzzle, bestProvided, bestReport = complete, puzzle, provided, report
		}
	}
	bestReport = steerTakuzuElo(grid(bestComplete), grid(bestPuzzle), bestProvided, bestReport, target, rng)

	gamer, err := New(t, bestPuzzle, bestProvided)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return gamer, bestReport, nil
}

const takuzuEloCandidates = 6

const takuzuPrefilledSpread = 0.08

const (
	takuzuEloTolerance = 40
	takuzuSteerSteps   = 24

	takuzuMaxSteerDensity = 0.66
)

func steerTakuzuElo(complete, puzzle grid, provided [][]bool, report difficulty.Report, targetPrefilled float64, rng *rand.Rand) difficulty.Report {
	if report.Metrics["solution_count"] != 1 {
		return report
	}
	size := len(puzzle)
	solver := newLineSolver(size)
	cells := make([]cellPos, 0, size*size)
	for range takuzuSteerSteps {
		gap := eloGap(report)
		if gap <= takuzuEloTolerance {
			break
		}
		addClue := report.ActualElo > report.TargetElo
		if addClue && report.Metrics["clue_density"] >= takuzuMaxSteerDensity {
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
			if !addClue && removalBreaksUniqueness(solver, puzzle, p, puzzle[p.y][p.x]) {
				continue
			}
			setClue(complete, puzzle, provided, p, addClue)
			next := scoreTakuzuElo(report.TargetElo, puzzle, provided, targetPrefilled)
			if eloGap(next) < gap {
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

func setClue(complete, puzzle grid, provided [][]bool, p cellPos, given bool) {
	provided[p.y][p.x] = given
	puzzle[p.y][p.x] = emptyCell
	if given {
		puzzle[p.y][p.x] = complete[p.y][p.x]
	}
}

func eloGap(report difficulty.Report) int {
	gap := int(report.ActualElo) - int(report.TargetElo)
	return max(gap, -gap)
}

func takuzuPrefilledForElo(base TakuzuMode, elo difficulty.Elo) float64 {
	bands := len(eloBands)
	pos := difficulty.Score01(elo)*float64(bands) - float64(difficulty.Band(elo, bands))
	return base.Prefilled + takuzuBandDensitySpan*(0.5-pos)
}

const takuzuBandDensitySpan = 0.10

func takuzuEloRNG(seed string, elo difficulty.Elo) *rand.Rand {
	sum := sha256.Sum256([]byte("takuzu\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

func scoreTakuzuElo(target difficulty.Elo, puzzle [][]rune, provided [][]bool, targetPrefilled float64) difficulty.Report {
	solver := newLineSolver(len(puzzle))
	solutions := solver.countGrid(grid(puzzle), 2)
	metrics := takuzuDifficultyMetrics(puzzle, provided, targetPrefilled, solutions)
	addLogicMetrics(metrics, solver.gradeLogic(grid(puzzle)))
	confidence := difficulty.ConfidenceHigh
	if solutions != 1 {
		confidence = difficulty.ConfidenceLow
	}

	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  takuzuActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

func takuzuDifficultyMetrics(puzzle [][]rune, provided [][]bool, targetPrefilled float64, solutions int) difficulty.Metrics {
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

	return difficulty.Metrics{
		"size":             float64(size),
		"cells":            float64(cells),
		"clue_count":       float64(clues),
		"empty_count":      float64(cells - clues),
		"clue_density":     takuzuRatio(clues, cells),
		"target_prefilled": targetPrefilled,
		"solution_count":   float64(solutions),
	}
}

var techniqueWeight = [techCount]float64{
	techRelation:      0,
	techPair:          0,
	techSandwich:      0,
	techBalance:       0,
	techLineAnalysis:  0.4,
	techDuplicate:     0.6,
	techContradiction: 0.9,
}

var techniqueEffort = [techCount]float64{
	techRelation:      0.02,
	techPair:          0.02,
	techSandwich:      0.02,
	techBalance:       0.02,
	techLineAnalysis:  1,
	techDuplicate:     1.5,
	techContradiction: 4,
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

func takuzuActualElo(metrics difficulty.Metrics) difficulty.Elo {
	technique, effort := LogicDifficulty(metrics)
	score := 0.25*takuzuNormalize(metrics["size"], 6, 14) +
		0.10*(1-takuzuNormalize(metrics["clue_density"], 0.28, 0.52)) +
		0.10*technique +
		0.55*effort

	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

const takuzuMaxEffort = 150

// LogicDifficulty reads the metrics addLogicMetrics wrote and returns the
// hardest technique's weight and the log-scaled reasoning effort, both on a
// 0..1 scale. A puzzle the techniques cannot finish rates 1 on technique.
func LogicDifficulty(metrics difficulty.Metrics) (technique, effort float64) {
	technique = 1
	if metrics["logic_solved"] == 1 {
		technique = 0
		if hardest := int(metrics["hardest_technique"]); hardest >= 0 {
			technique = techniqueWeight[hardest]
		}
	}
	effort = takuzuNormalize(math.Log1p(metrics["logic_effort"]), 0, math.Log1p(takuzuMaxEffort))
	return technique, effort
}

func takuzuNormalize(value, low, high float64) float64 {
	if high <= low || value <= low {
		return 0
	}
	if value >= high {
		return 1
	}
	return (value - low) / (high - low)
}

func takuzuRatio(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return eloBands[difficulty.Band(elo, len(eloBands))].generateElo(ctx, seed, elo)
}
