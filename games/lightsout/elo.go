package lightsout

import (
	"context"
	"math"
	"math/bits"
	"math/rand/v2"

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
	rng := difficulty.EloRNG("lightsout", seed, elo)
	grid, report := generateLightsOutEloGrid(spec, rng, elo)

	mode := m

	g := newFromGrid(mode.Width, mode.Height, grid)
	return g, report, nil
}

func lightsOutSpecForMode(mode Mode) eloSpec {
	return eloSpec{width: mode.Width, height: mode.Height}
}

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

const lightsOutBandWidth = 750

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

func scoreLightsOutGrid(target difficulty.Elo, grid [][]bool) difficulty.Report {
	metrics := lightsOutMetrics(grid)
	low, capMoves := lightsOutEloRange(int(metrics["width"]), int(metrics["height"]))
	frac := difficulty.Normalize(metrics["min_solution_moves"], 1, float64(capMoves))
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

	minMoves, solutions := lightsOutSolutions(grid)
	solvable := 0.0
	if solutions > 0 {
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
		"solution_count":     float64(solutions),
	}
}

// lightsOutSolutions counts the press sets that clear grid and the size of
// the smallest. Each first-row press set forces every later row by light
// chasing, so trying all of them covers every solution; rows are bitmasks.
func lightsOutSolutions(grid [][]bool) (minMoves, solutions int) {
	height := len(grid)
	if height == 0 {
		return 0, 1
	}
	width := len(grid[0])
	if width == 0 {
		return 0, 1
	}

	rows := make([]uint64, height)
	for y := range grid {
		for x, on := range grid[y] {
			if on {
				rows[y] |= 1 << x
			}
		}
	}
	full := uint64(1)<<width - 1
	work := make([]uint64, height)

	best := width*height + 1
	for firstRow := range uint64(1) << width {
		copy(work, rows)
		moves := 0
		press := firstRow
		for y := range height {
			moves += bits.OnesCount64(press)
			work[y] ^= (press ^ press<<1 ^ press>>1) & full
			if y+1 < height {
				work[y+1] ^= press
			}
			press = work[y]
		}
		if press == 0 {
			solutions++
			best = min(best, moves)
		}
	}

	if solutions == 0 {
		return 0, 0
	}
	return best, solutions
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
	return eloBandFor(elo).generateElo(ctx, seed, elo)
}

// eloBandFor picks the largest board whose graded range starts at or below
// elo, so a band's first target is its easiest puzzle rather than the
// previous board's hardest, which random presses rarely reach.
func eloBandFor(elo difficulty.Elo) Mode {
	band := eloBands[0]
	for _, mode := range eloBands[1:] {
		if low, _ := lightsOutEloRange(mode.Width, mode.Height); low <= elo {
			band = mode
		}
	}
	return band
}
