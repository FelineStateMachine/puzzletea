package takuzu

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

func TestSpawnEloRejectsInvalidElo(t *testing.T) {
	mode := NewMode(8, 0.4)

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

func TestSpawnEloContextCanceled(t *testing.T) {
	mode := NewMode(8, 0.4)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	gamer, report, err := mode.generateElo(ctx, "seed", 1200)
	if err == nil {
		t.Fatal("SpawnEloContext returned nil error for canceled context")
	}
	if gamer != nil {
		t.Fatalf("gamer = %#v, want nil", gamer)
	}
	if !reflect.DeepEqual(report, difficulty.Report{}) {
		t.Fatalf("report = %#v, want zero report", report)
	}
}

func TestSpawnEloDeterministicForSameSeedAndElo(t *testing.T) {
	mode := NewMode(8, 0.4)
	const seed = "takuzu-deterministic"
	const elo = difficulty.Elo(1700)

	gamerA, reportA, err := mode.generateElo(context.Background(), seed, elo)
	if err != nil {
		t.Fatalf("first SpawnElo returned error: %v", err)
	}
	gamerB, reportB, err := mode.generateElo(context.Background(), seed, elo)
	if err != nil {
		t.Fatalf("second SpawnElo returned error: %v", err)
	}

	saveA, err := gamerA.GetSave()
	if err != nil {
		t.Fatalf("first GetSave returned error: %v", err)
	}
	saveB, err := gamerB.GetSave()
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
	mode := NewMode(8, 0.4)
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
		"size":              1,
		"cells":             1,
		"clue_count":        1,
		"empty_count":       1,
		"clue_density":      0,
		"target_prefilled":  0,
		"solution_count":    1,
		"logic_solved":      0,
		"hardest_technique": -1,
		"logic_effort":      0,
	}
	for key, min := range requiredMetrics {
		got, ok := report.Metrics[key]
		if !ok {
			t.Fatalf("Metrics[%q] missing from %#v", key, report.Metrics)
		}
		if got < min {
			t.Fatalf("Metrics[%q] = %f, want >= %f", key, got, min)
		}
	}
}

func TestSpawnEloLandsNearTarget(t *testing.T) {
	if testing.Short() {
		t.Skip("generates 14x14 puzzles")
	}
	total := 0
	targets := []difficulty.Elo{500, 1000, 1500, 2000, 2500, 3000}
	for _, elo := range targets {
		_, report, err := spawnElo(context.Background(), "near", elo)
		if err != nil {
			t.Fatal(err)
		}
		d := int(report.ActualElo) - int(elo)
		total += max(d, -d)
	}
	if mean := total / len(targets); mean > 200 {
		t.Fatalf("mean Elo error %d", mean)
	}
}

func TestRecarveTakuzuEloKeepsUniquePuzzles(t *testing.T) {
	recarved := 0
	for i := range 8 {
		target := difficulty.Elo(750)
		base := takuzuPrefilledForElo(eloBands[1], target)
		rng := difficulty.EloRNG("takuzu", fmt.Sprintf("recarve-%d", i), target)
		complete := generateCompleteSeeded(8, rng)
		puzzle, provided := generatePuzzleSeeded(complete, 8, base, rng)
		report := scoreTakuzuElo(target, puzzle, provided, base)
		if report.Metrics["solution_count"] != 1 {
			continue
		}
		// Push the round off target so the recarve always runs.
		report.ActualElo = target + 2*takuzuRoundTolerance
		puzzle, provided, next, ok := recarveTakuzuElo(complete, report, base, rng)
		if !ok {
			t.Fatal("recarve did not run for an off-target round")
		}
		recarved++
		if n := newLineSolver(8).countGrid(puzzle, 2); n != 1 {
			t.Fatalf("recarved puzzle has %d solutions", n)
		}
		for y := range puzzle {
			for x := range puzzle[y] {
				if provided[y][x] != (puzzle[y][x] != emptyCell) || provided[y][x] && puzzle[y][x] != complete[y][x] {
					t.Fatalf("cell (%d,%d) given %v holds %q, solution %q", x, y, provided[y][x], puzzle[y][x], complete[y][x])
				}
			}
		}
		if next.Metrics["logic_solved"] != 1 {
			t.Fatal("recarved puzzle is not logic-solvable")
		}
	}
	if recarved == 0 {
		t.Fatal("no unique candidates to recarve")
	}
}
