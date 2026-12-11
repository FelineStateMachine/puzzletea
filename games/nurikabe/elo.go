package nurikabe

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"math/rand/v2"
	"strconv"
	"sync"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

func (n NurikabeMode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	puzzles, err := generateUniquePuzzles(ctx, n, nurikabeEloRNG(seed, elo), nurikabeCandidateCount(n, elo))
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	reports := make([]difficulty.Report, len(puzzles))
	var wg sync.WaitGroup
	for i, puzzle := range puzzles {
		wg.Add(1)
		go func() {
			defer wg.Done()
			reports[i] = scoreNurikabeElo(ctx, elo, puzzle)
		}()
	}
	wg.Wait()
	var best Puzzle
	var bestReport difficulty.Report
	for i, report := range reports {
		if difficulty.BetterCandidate(report, bestReport, elo, i > 0) {
			best, bestReport = puzzles[i], report
		}
	}

	gamer, err := New(n, best)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return gamer, bestReport, nil
}

func nurikabeCandidateCount(mode NurikabeMode, elo difficulty.Elo) int {
	largest := eloBands[len(eloBands)-1]
	scale := float64(largest.Width*largest.Height) / float64(mode.Width*mode.Height)
	return int(math.Round(float64(difficulty.CandidateCount(elo)) * min(4, max(1, scale))))
}

func nurikabeEloRNG(seed string, elo difficulty.Elo) *rand.Rand {
	sum := sha256.Sum256([]byte("nurikabe\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

func scoreNurikabeElo(ctx context.Context, target difficulty.Elo, puzzle Puzzle) difficulty.Report {
	metrics := nurikabeDifficultyMetrics(puzzle)
	grade := gradeLogic(puzzle)
	addLogicMetrics(metrics, grade)

	confidence := difficulty.ConfidenceHigh
	if grade.Solved {
		metrics["solution_count"] = 1
	} else {
		solutions, _, err := CountSolutionsContext(ctx, puzzle, 2, 200000)
		metrics["solution_count"] = float64(solutions)
		if err != nil {
			confidence = difficulty.ConfidenceLow
		} else if solutions != 1 {
			confidence = difficulty.ConfidenceMedium
		}
	}

	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  nurikabeActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

var techniqueEffort = [techCount]float64{
	techComplete:      0.05,
	techSeparate:      0.05,
	techUnreachable:   0.05,
	techPool:          0.05,
	techIslandExit:    0.05,
	techSeaExit:       0.05,
	techCorner:        0.3,
	techSeaCut:        0.5,
	techContradiction: 1,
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

func nurikabeDifficultyMetrics(puzzle Puzzle) difficulty.Metrics {
	metrics := difficulty.Metrics{
		"width":         float64(puzzle.Width),
		"height":        float64(puzzle.Height),
		"cells":         float64(puzzle.Width * puzzle.Height),
		"unknown_count": float64(puzzle.Width * puzzle.Height),
	}

	sizes := make([]int, 0, puzzle.Width*puzzle.Height)
	for y := range puzzle.Height {
		for x := range puzzle.Width {
			clue := puzzle.Clues[y][x]
			if clue <= 0 {
				continue
			}
			metrics["clue_count"]++
			metrics["island_cells"] += float64(clue)
			sizes = append(sizes, clue)
			if clue == 1 {
				metrics["singleton_clues"]++
			}
			if float64(clue) > metrics["largest_island"] {
				metrics["largest_island"] = float64(clue)
			}
		}
	}

	if metrics["clue_count"] > 0 {
		metrics["average_island"] = metrics["island_cells"] / metrics["clue_count"]
		metrics["singleton_ratio"] = metrics["singleton_clues"] / metrics["clue_count"]
		metrics["size_entropy"] = componentSizeEntropy(sizes)
		metrics["normalized_spread"] = normalizedSpread(sizes)
	}
	metrics["sea_cells"] = metrics["cells"] - metrics["island_cells"]
	metrics["clue_density"] = metrics["clue_count"] / metrics["cells"]
	metrics["sea_ratio"] = metrics["sea_cells"] / metrics["cells"]
	metrics["unknown_count"] = metrics["cells"] - metrics["clue_count"]

	return metrics
}

func nurikabeActualElo(metrics difficulty.Metrics) difficulty.Elo {
	knot := nurikabeKnotAt(metrics["cells"])
	frac := 1.0
	if metrics["logic_solved"] == 1 {
		effort := max(metrics["logic_effort"], knot.effortLow)
		frac = normalizeNurikabeMetric(math.Log(effort), math.Log(knot.effortLow), math.Log(knot.effortHigh))
	}
	return difficulty.ClampElo(difficulty.Elo(math.Round(knot.low + frac*nurikabeBandWidth)))
}

type nurikabeKnot struct{ cells, low, effortLow, effortHigh float64 }

var nurikabeKnots = [...]nurikabeKnot{
	{25, 0, 1.6, 6.5},
	{49, 600, 3.8, 12.5},
	{81, 1200, 7.3, 17.5},
	{121, 1800, 8.5, 21},
	{144, 2400, 8.7, 20},
}

const nurikabeBandWidth = 600

func nurikabeKnotAt(cells float64) nurikabeKnot {
	if cells <= nurikabeKnots[0].cells {
		return nurikabeKnots[0]
	}
	for i := 1; i < len(nurikabeKnots); i++ {
		a, b := nurikabeKnots[i-1], nurikabeKnots[i]
		if cells <= b.cells {
			f := (cells - a.cells) / (b.cells - a.cells)
			return nurikabeKnot{
				cells:      cells,
				low:        a.low + f*(b.low-a.low),
				effortLow:  a.effortLow + f*(b.effortLow-a.effortLow),
				effortHigh: a.effortHigh + f*(b.effortHigh-a.effortHigh),
			}
		}
	}
	return nurikabeKnots[len(nurikabeKnots)-1]
}

func normalizeNurikabeMetric(value, low, high float64) float64 {
	if value <= low {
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
