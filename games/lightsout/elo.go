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

func (m Mode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}
	if err := ctx.Err(); err != nil {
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
	for i := range lightsOutCandidates {
		if best != nil && i >= lightsOutMinCandidates && difficulty.Gap(bestReport, target) <= lightsOutTolerance {
			break
		}
		presses := min(cells, aim+i/4)
		candidate := pressDistinctCells(spec.width, spec.height, presses, rng)
		report := scoreLightsOutGrid(target, candidate)
		if best == nil || difficulty.Gap(report, target) < difficulty.Gap(bestReport, target) {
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

// Each candidate costs microseconds, so a request keeps drawing until one
// lands within tolerance; near Elo 3000 a 9x9 board rarely needs 33 moves.
const (
	lightsOutMinCandidates = 24
	lightsOutCandidates    = 192
	lightsOutTolerance     = 10
)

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
		"light_density":      difficulty.Ratio(lightsOn, cells),
		"min_solution_moves": float64(minMoves),
		"move_density":       difficulty.Ratio(minMoves, cells),
		"solvable":           solvable,
		"solution_count":     float64(solutions),
	}
}

// lightsOutSolutions counts the press sets that clear grid and the size of
// the smallest. Light chasing makes every later row a function of the
// first-row presses f, and both the lights left in the bottom row and the
// full press pattern are affine in f over GF(2). Gaussian elimination on the
// width x width bottom-row system, with rows as uint64 bitmasks, yields one
// solution and a null-space basis; the minimum then comes from XORing press
// patterns in Gray-code order instead of chasing every first row.
func lightsOutSolutions(grid [][]bool) (minMoves, solutions int) {
	height := len(grid)
	if height == 0 {
		return 0, 1
	}
	width := len(grid[0])
	if width == 0 {
		return 0, 1
	}

	// One buffer: the grid rows, an all-dark grid, the chase scratch rows,
	// the current press pattern, and one pattern per free variable.
	buf := make([]uint64, (4+width)*height)
	rows, zero, work, pattern := buf[:height], buf[height:2*height], buf[2*height:3*height], buf[3*height:4*height]
	free := buf[4*height:]
	for y := range grid {
		for x, on := range grid[y] {
			if on {
				rows[y] |= 1 << x
			}
		}
	}
	full := uint64(1)<<width - 1

	// The bottom-row residue is r0 ^ A·f. Equation i reads bit i of the
	// residue; bit j of eq[i] is column j of A, and bit width is the
	// right-hand side.
	eq := make([]uint64, width)
	r0 := chase(rows, work, nil, 0, full)
	for i := range width {
		eq[i] = (r0 >> i & 1) << width
	}
	for j := range width {
		col := chase(zero, work, nil, 1<<j, full)
		for i := range width {
			eq[i] |= (col >> i & 1) << j
		}
	}

	// Reduce to reduced row echelon form.
	var pivotCol [64]int
	rank := 0
	for j := range width {
		p := rank
		for p < width && eq[p]>>j&1 == 0 {
			p++
		}
		if p == width {
			continue
		}
		eq[rank], eq[p] = eq[p], eq[rank]
		for k := range width {
			if k != rank && eq[k]>>j&1 != 0 {
				eq[k] ^= eq[rank]
			}
		}
		pivotCol[rank] = j
		rank++
	}
	for i := rank; i < width; i++ {
		if eq[i]>>width != 0 {
			return 0, 0
		}
	}

	// Free variables are zero in the particular solution; each one set alone
	// (with its pivots) is a null-space vector whose press pattern on a dark
	// board gets XORed in.
	var particular, pivots uint64
	for r := range rank {
		pivots |= 1 << pivotCol[r]
		particular |= (eq[r] >> width & 1) << pivotCol[r]
	}
	nullity := 0
	for f := range width {
		if pivots>>f&1 != 0 {
			continue
		}
		v := uint64(1) << f
		for r := range rank {
			v |= (eq[r] >> f & 1) << pivotCol[r]
		}
		chase(zero, work, free[nullity*height:(nullity+1)*height], v, full)
		nullity++
	}

	chase(rows, work, pattern, particular, full)
	best := popcount(pattern)
	for k := uint64(1); k < 1<<nullity; k++ {
		flip := free[bits.TrailingZeros64(k)*height:]
		for y := range pattern {
			pattern[y] ^= flip[y]
		}
		best = min(best, popcount(pattern))
	}
	return best, 1 << nullity
}

// chase presses first on row 0, then each later row under the lights left
// on above it, and returns the lights left in the bottom row. When presses
// is non-nil it records each row's presses.
func chase(rows, work, presses []uint64, first, full uint64) uint64 {
	copy(work, rows)
	press := first
	for y := range work {
		if presses != nil {
			presses[y] = press
		}
		work[y] ^= (press ^ press<<1 ^ press>>1) & full
		if y+1 < len(work) {
			work[y+1] ^= press
		}
		press = work[y]
	}
	return press
}

func popcount(rows []uint64) int {
	n := 0
	for _, r := range rows {
		n += bits.OnesCount64(r)
	}
	return n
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
