package lightsout

import (
	"context"
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

func TestSpawnEloRejectsInvalidElo(t *testing.T) {
	mode := NewMode(5, 5)

	tests := []difficulty.Elo{
		difficulty.MinElo - 1,
		difficulty.SoftCapElo + 1,
	}
	for _, elo := range tests {
		t.Run(fmt.Sprint(elo), func(t *testing.T) {
			gamer, report, err := mode.generateElo(context.Background(), "seed", elo)
			if err == nil {
				t.Fatalf("SpawnElo(%d) error = nil, want invalid Elo error", elo)
			}
			if gamer != nil {
				t.Fatalf("SpawnElo(%d) gamer = %#v, want nil", elo, gamer)
			}
			if !reflect.DeepEqual(report, difficulty.Report{}) {
				t.Fatalf("SpawnElo(%d) report = %#v, want zero report", elo, report)
			}
		})
	}
}

func TestSpawnEloDeterministicForSameSeedAndElo(t *testing.T) {
	mode := NewMode(5, 5)
	const seed = "lightsout-deterministic"
	const elo = difficulty.Elo(1700)

	gamerA, reportA, err := mode.generateElo(context.Background(), seed, elo)
	if err != nil {
		t.Fatalf("first SpawnElo returned error: %v", err)
	}
	gamerB, reportB, err := mode.generateElo(context.Background(), seed, elo)
	if err != nil {
		t.Fatalf("second SpawnElo returned error: %v", err)
	}

	saveA, err := gamerA.(Model).GetSave()
	if err != nil {
		t.Fatalf("first GetSave returned error: %v", err)
	}
	saveB, err := gamerB.(Model).GetSave()
	if err != nil {
		t.Fatalf("second GetSave returned error: %v", err)
	}

	if string(saveA) != string(saveB) {
		t.Fatalf("SpawnElo saves differ for same seed and Elo:\n%s\n%s", saveA, saveB)
	}
	if !reflect.DeepEqual(reportA, reportB) {
		t.Fatalf("report mismatch for same seed/Elo:\n%#v\n\n%#v", reportA, reportB)
	}
}

func TestSpawnEloPopulatesDifficultyReport(t *testing.T) {
	mode := NewMode(5, 5)
	const target = difficulty.Elo(2200)

	gamer, report, err := mode.generateElo(context.Background(), "report-fields", target)
	if err != nil {
		t.Fatalf("SpawnElo returned error: %v", err)
	}
	if gamer == nil {
		t.Fatal("SpawnElo returned nil gamer")
	}
	if report.TargetElo != target {
		t.Fatalf("TargetElo = %d, want %d", report.TargetElo, target)
	}
	if err := difficulty.ValidateElo(report.ActualElo); err != nil {
		t.Fatalf("ActualElo = %d is invalid: %v", report.ActualElo, err)
	}
	if report.Confidence == "" {
		t.Fatal("Confidence is empty")
	}

	requiredMetrics := map[string]float64{
		"width":              1,
		"height":             1,
		"cells":              1,
		"lights_on":          1,
		"light_density":      0,
		"min_solution_moves": 1,
		"move_density":       0,
		"solvable":           1,
		"solution_count":     1,
	}
	for key, min := range requiredMetrics {
		got, ok := report.Metrics[key]
		if !ok {
			t.Fatalf("Metrics[%q] missing from %#v", key, report.Metrics)
		}
		if got < min {
			t.Fatalf("Metrics[%q] = %v, want >= %v", key, got, min)
		}
	}
}

func TestSpawnEloPreservesSelectedDimensions(t *testing.T) {
	mode := NewMode(3, 3)
	for _, elo := range []difficulty.Elo{100, 2800} {
		_, report, err := mode.generateElo(context.Background(), "fixed-size", elo)
		if err != nil {
			t.Fatalf("SpawnElo(%d) returned error: %v", elo, err)
		}
		if got, want := report.Metrics["width"], 3.0; got != want {
			t.Fatalf("SpawnElo(%d) width metric = %.0f, want %.0f", elo, got, want)
		}
		if got, want := report.Metrics["height"], 3.0; got != want {
			t.Fatalf("SpawnElo(%d) height metric = %.0f, want %.0f", elo, got, want)
		}
	}
}

func TestSpawnEloLandsNearTarget(t *testing.T) {
	for elo := difficulty.Elo(0); elo <= difficulty.SoftCapElo; elo += 250 {
		for _, seed := range []string{"a", "b", "c"} {
			_, report, err := spawnElo(context.Background(), seed, elo)
			if err != nil {
				t.Fatal(err)
			}
			if d := eloDistance(report.ActualElo, elo); d > 60 {
				t.Fatalf("target %d seed %s: actual %d", elo, seed, report.ActualElo)
			}
		}
	}
}

func TestLightsOutSolutionsMatchesGridSearch(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for i := range 500 {
		width, height := 1+rng.IntN(9), 1+rng.IntN(9)
		grid := make([][]bool, height)
		for y := range grid {
			grid[y] = make([]bool, width)
			for x := range grid[y] {
				grid[y][x] = rng.IntN(2) == 0
			}
		}
		gotMoves, gotSolutions := lightsOutSolutions(grid)
		wantMoves, wantSolutions := gridSearchSolutions(grid)
		if gotMoves != wantMoves || gotSolutions != wantSolutions {
			t.Fatalf("case %d %dx%d: got (%d, %d), want (%d, %d)",
				i, width, height, gotMoves, gotSolutions, wantMoves, wantSolutions)
		}
	}
}

// gridSearchSolutions light-chases on a copied grid with Toggle, as a
// reference for the bitmask solver.
func gridSearchSolutions(grid [][]bool) (minMoves, solutions int) {
	height, width := len(grid), len(grid[0])
	best := width*height + 1
	for firstRow := range 1 << width {
		work := make([][]bool, height)
		for y := range grid {
			work[y] = append([]bool(nil), grid[y]...)
		}
		moves := 0
		for x := range width {
			if firstRow&(1<<x) != 0 {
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
		if IsSolved(work) {
			solutions++
			best = min(best, moves)
		}
	}
	if solutions == 0 {
		return 0, 0
	}
	return best, solutions
}
