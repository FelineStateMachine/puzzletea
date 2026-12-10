package lightsout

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

type eloSpec struct {
	width  int
	height int
}

func (m Mode) generateElo(_ context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	spec := lightsOutSpecForMode(m)
	rng := lightsOutRandForElo(seed, elo)
	grid, report := generateLightsOutEloGrid(spec, rng, elo)

	mode := m

	g := newFromGrid(mode.Width, mode.Height, grid)
	return g, report, nil
}

func lightsOutSpecForMode(mode Mode) eloSpec {
	return eloSpec{width: mode.Width, height: mode.Height}
}

func lightsOutRandForElo(seed string, elo difficulty.Elo) *rand.Rand {
	sum := sha256.Sum256([]byte("lightsout\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

// generateLightsOutEloGrid builds puzzles by pressing a chosen number of
// distinct cells. Difficulty within a board size follows the shortest
// solution, so the press count is aimed at the move count the target Elo
// asks for. On boards where some press patterns cancel out (5x5 and 9x9)
// the shortest solution can be shorter than the presses, so candidates try a
// few press counts at and above the aim and the closest rating wins.
func generateLightsOutEloGrid(spec eloSpec, rng *rand.Rand, target difficulty.Elo) ([][]bool, difficulty.Report) {
	cells := spec.width * spec.height
	low, capMoves := lightsOutEloRange(spec.width, spec.height)
	frac := math.Max(0, math.Min(1, float64(target-low)/lightsOutBandWidth))
	aim := 1 + int(math.Round(frac*float64(capMoves-1)))

	var best [][]bool
	var bestReport difficulty.Report
	for i := range 24 {
		presses := min(cells, aim+i/4)
		candidate := pressDistinctCells(spec.width, spec.height, presses, rng)
		report := scoreLightsOutGrid(target, candidate)
		if best == nil || eloDistance(report.ActualElo, target) < eloDistance(bestReport.ActualElo, target) {
			best = candidate
			bestReport = report
		}
	}
	return best, bestReport
}

// pressDistinctCells presses n distinct random cells of an all-off board.
// The board is never left solved.
func pressDistinctCells(width, height, n int, rng *rand.Rand) [][]bool {
	grid := make([][]bool, height)
	for y := range height {
		grid[y] = make([]bool, width)
	}
	order := rng.Perm(width * height)
	for _, cell := range order[:n] {
		Toggle(grid, cell%width, cell/width)
	}
	if IsSolved(grid) {
		Toggle(grid, rng.IntN(width), rng.IntN(height))
	}
	return grid
}

// lightsOutBandWidth is the Elo span one board size covers.
const lightsOutBandWidth = 750

// lightsOutEloRange gives the lowest Elo for a board and the longest
// shortest solution it rates against. Board size sets the band: 3x3, 5x5,
// 7x7 and 9x9 start at 0, 750, 1500 and 2250, the same split the Elo bands
// use, and other sizes fall between by cell count. The longest shortest
// solutions (9, 15, 35 and 33 moves) were measured over 3000 random boards
// each; other sizes use 45 percent of their cells.
func lightsOutEloRange(width, height int) (difficulty.Elo, int) {
	cells := float64(width * height)
	knots := [...]struct{ cells, low float64 }{{9, 0}, {25, 750}, {49, 1500}, {81, 2250}}
	low := 0.0
	switch {
	case cells <= knots[0].cells:
		low = 0
	case cells >= knots[len(knots)-1].cells:
		low = knots[len(knots)-1].low
	default:
		for i := 1; i < len(knots); i++ {
			if cells <= knots[i].cells {
				a, b := knots[i-1], knots[i]
				low = a.low + (cells-a.cells)/(b.cells-a.cells)*(b.low-a.low)
				break
			}
		}
	}

	capMoves := max(2, int(math.Round(0.45*cells)))
	if width == height {
		switch width {
		case 3:
			capMoves = 9
		case 5:
			capMoves = 15
		case 7:
			capMoves = 35
		case 9:
			capMoves = 33
		}
	}
	return difficulty.Elo(math.Round(low)), capMoves
}

// scoreLightsOutGrid rates a board by its size band plus how far its
// shortest solution reaches toward the longest one for that size.
func scoreLightsOutGrid(target difficulty.Elo, grid [][]bool) difficulty.Report {
	metrics := lightsOutMetrics(grid)
	low, capMoves := lightsOutEloRange(int(metrics["width"]), int(metrics["height"]))
	frac := normalizeLightsOut(metrics["min_solution_moves"], 1, float64(capMoves))
	elo := float64(low) + frac*lightsOutBandWidth

	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  difficulty.ClampElo(difficulty.Elo(math.Round(elo))),
		Confidence: difficulty.ConfidenceHigh,
		Metrics:    metrics,
	}
}

func lightsOutMetrics(grid [][]bool) difficulty.Metrics {
	height := len(grid)
	width := 0
	if height > 0 {
		width = len(grid[0])
	}
	cells := width * height
	lightsOn := 0
	for y := range grid {
		for x := range grid[y] {
			if grid[y][x] {
				lightsOn++
			}
		}
	}

	minMoves, solved := minSolutionMoves(grid)
	solvable := 0.0
	if solved {
		solvable = 1
	}

	return difficulty.Metrics{
		"width":              float64(width),
		"height":             float64(height),
		"cells":              float64(cells),
		"lights_on":          float64(lightsOn),
		"light_density":      ratio(lightsOn, cells),
		"min_solution_moves": float64(minMoves),
		"move_density":       ratio(minMoves, cells),
		"solvable":           solvable,
	}
}

func minSolutionMoves(grid [][]bool) (int, bool) {
	height := len(grid)
	if height == 0 {
		return 0, true
	}
	width := len(grid[0])
	if width == 0 {
		return 0, true
	}

	best := width*height + 1
	for firstRowMask := range 1 << width {
		work := copyBoolGrid(grid)
		moves := 0

		for x := range width {
			if firstRowMask&(1<<x) != 0 {
				Toggle(work, x, 0)
				moves++
			}
		}

		for y := 1; y < height; y++ {
			for x := range width {
				if work[y-1][x] {
					Toggle(work, x, y)
					moves++
				}
			}
		}

		if IsSolved(work) && moves < best {
			best = moves
		}
	}

	if best == width*height+1 {
		return 0, false
	}
	return best, true
}

func copyBoolGrid(grid [][]bool) [][]bool {
	copied := make([][]bool, len(grid))
	for y := range grid {
		copied[y] = make([]bool, len(grid[y]))
		copy(copied[y], grid[y])
	}
	return copied
}

func normalizeLightsOut(value, minValue, maxValue float64) float64 {
	if maxValue <= minValue {
		return 0
	}
	return math.Max(0, math.Min(1, (value-minValue)/(maxValue-minValue)))
}

func ratio(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

func eloDistance(a, b difficulty.Elo) difficulty.Elo {
	if a > b {
		return a - b
	}
	return b - a
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return eloBands[difficulty.Band(elo, len(eloBands))].generateElo(ctx, seed, elo)
}
