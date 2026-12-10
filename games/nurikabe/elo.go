package nurikabe

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

func (n NurikabeMode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	mode := nurikabeModeForElo(n, elo)
	var best Puzzle
	var bestReport difficulty.Report
	haveBest := false
	var lastErr error
	for candidate := range nurikabeEloCandidates {
		puzzle, err := GenerateSeededWithContext(ctx, mode, nurikabeEloRNG(nurikabeCandidateSeed(seed, candidate), elo))
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				break
			}
			continue
		}
		report := scoreNurikabeElo(ctx, elo, puzzle)
		if difficulty.BetterCandidate(report, bestReport, elo, haveBest) {
			best, bestReport, haveBest = puzzle, report, true
		}
	}
	if !haveBest {
		return nil, difficulty.Report{}, lastErr
	}

	gamer, err := New(mode, best)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return gamer, bestReport, nil
}

// nurikabeEloCandidates is how many puzzles generateElo builds per request.
// Board size fixes the band; within it, how many guesses a puzzle needs
// varies widely from seed to seed, so the closest of a few lands near the
// target.
const nurikabeEloCandidates = 4

func nurikabeCandidateSeed(seed string, candidate int) string {
	if candidate == 0 {
		return seed
	}
	return seed + "\x00candidate:" + strconv.Itoa(candidate)
}

func nurikabeModeForElo(base NurikabeMode, elo difficulty.Elo) NurikabeMode {
	score := difficulty.Score01(elo)
	clueDensity := 0.28 - score*0.08
	maxIslandSize := max(1, min(base.Width*base.Height, max(base.Width, base.Height)+int(math.Round(score*5))))

	mode := base
	mode.ClueDensity = clueDensity
	mode.MaxIslandSize = maxIslandSize
	return mode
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
	metrics["target_clue_density"] = puzzleClueDensity(puzzle)

	solutions, stats, err := CountSolutionsContext(ctx, puzzle, 2, 200000)
	metrics["solution_count"] = float64(solutions)
	metrics["solver_nodes"] = float64(stats.Nodes)
	metrics["branches"] = float64(stats.Branches)
	metrics["max_depth"] = float64(stats.MaxDepth)

	confidence := difficulty.ConfidenceHigh
	if err != nil {
		confidence = difficulty.ConfidenceLow
		if errors.Is(err, errNodeLimit) ||
			errors.Is(err, context.Canceled) ||
			errors.Is(err, context.DeadlineExceeded) {
			metrics["solver_limited"] = 1
		}
	} else if solutions != 1 {
		confidence = difficulty.ConfidenceMedium
	}

	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  nurikabeActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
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

// nurikabeActualElo rates a puzzle by its board size plus how hard it is
// to solve for that size. Size sets the band: 5x5, 7x7, 9x9, 11x11 and
// 12x12 start at 0, 600, 1200, 1800 and 2400, the split the Elo bands use,
// and other sizes fall between by cell count. Within a band the rating
// follows how often the propagating solver must guess (most of the weight)
// and how sparse the clues are. Guesses stand in for the trial-and-error
// steps that make logic puzzles hard for people (Pelanek 2014); raw search
// nodes and size no longer add on top of the band.
func nurikabeActualElo(metrics difficulty.Metrics) difficulty.Elo {
	cells := metrics["cells"]
	low := nurikabeBandLow(cells)
	maxBranches := math.Max(8, 0.4*cells)
	guessFrac := normalizeNurikabeMetric(math.Log1p(metrics["branches"]), 0, math.Log1p(maxBranches))
	sparseFrac := 1 - normalizeNurikabeMetric(metrics["clue_density"], 0.15, 0.20)
	frac := 0.75*guessFrac + 0.25*sparseFrac

	if metrics["solution_count"] != 1 && metrics["solver_limited"] == 0 {
		frac *= 0.85
	}
	return difficulty.ClampElo(difficulty.Elo(math.Round(low + frac*nurikabeBandWidth)))
}

const nurikabeBandWidth = 600

func nurikabeBandLow(cells float64) float64 {
	knots := [...]struct{ cells, low float64 }{{25, 0}, {49, 600}, {81, 1200}, {121, 1800}, {144, 2400}}
	if cells <= knots[0].cells {
		return 0
	}
	for i := 1; i < len(knots); i++ {
		if cells <= knots[i].cells {
			a, b := knots[i-1], knots[i]
			return a.low + (cells-a.cells)/(b.cells-a.cells)*(b.low-a.low)
		}
	}
	return knots[len(knots)-1].low
}

func puzzleClueDensity(puzzle Puzzle) float64 {
	cells := puzzle.Width * puzzle.Height
	if cells == 0 {
		return 0
	}
	clues := 0
	for y := range puzzle.Height {
		for x := range puzzle.Width {
			if puzzle.Clues[y][x] > 0 {
				clues++
			}
		}
	}
	return float64(clues) / float64(cells)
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
