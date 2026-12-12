package sudokurgb

import (
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

func TestSpawnEloRejectsInvalidElo(t *testing.T) {
	gamer, report, err := spawnElo(t.Context(), "seed", difficulty.SoftCapElo+1)
	if err == nil {
		t.Fatal("SpawnElo returned nil error")
	}
	if gamer != nil {
		t.Fatalf("gamer = %#v, want nil", gamer)
	}
	if !reflect.DeepEqual(report, difficulty.Report{}) {
		t.Fatalf("report = %#v, want zero report", report)
	}
}

func TestSpawnEloDeterministicForSameSeedAndElo(t *testing.T) {
	gameA, reportA, err := spawnElo(t.Context(), "same-seed", 1200)
	if err != nil {
		t.Fatal(err)
	}
	gameB, reportB, err := spawnElo(t.Context(), "same-seed", 1200)
	if err != nil {
		t.Fatal(err)
	}

	saveA, err := gameA.GetSave()
	if err != nil {
		t.Fatal(err)
	}
	saveB, err := gameB.GetSave()
	if err != nil {
		t.Fatal(err)
	}
	if string(saveA) != string(saveB) {
		t.Fatalf("SpawnElo saves differ for same seed and Elo:\n%s\n%s", saveA, saveB)
	}
	if !reflect.DeepEqual(reportA, reportB) {
		t.Fatalf("reports differ:\n%#v\n%#v", reportA, reportB)
	}
}

func TestSpawnEloReportPopulated(t *testing.T) {
	_, report, err := spawnElo(t.Context(), "report-seed", 1800)
	if err != nil {
		t.Fatal(err)
	}
	if report.TargetElo != 1800 {
		t.Fatalf("TargetElo = %d, want 1800", report.TargetElo)
	}
	if err := difficulty.ValidateElo(report.ActualElo); err != nil {
		t.Fatalf("ActualElo = %d is invalid: %v", report.ActualElo, err)
	}
	if report.Confidence == "" {
		t.Fatal("Confidence is empty")
	}
	for _, key := range []string{"clue_count", "unknown_count", "solution_count", "logic_solved", "hardest_technique", "logic_effort"} {
		if _, ok := report.Metrics[key]; !ok {
			t.Fatalf("metric %q missing from %+v", key, report.Metrics)
		}
	}
}

func TestAddClueAndRedigHandleEdgeBoards(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	var solution grid
	full := make([]cell, 0, cellCount)
	for y := range gridSize {
		for x := range gridSize {
			solution[y][x] = cell{x: x, y: y, v: 1}
			full = append(full, solution[y][x])
		}
	}

	if got := addClue(full, &solution, rng); len(got) != cellCount {
		t.Fatalf("addClue on a full board returned %d cells, want %d", len(got), cellCount)
	}
	if got := redig(nil, 0, &altIndex{solution: &solution}, rng); len(got) != 0 {
		t.Fatalf("redig on an empty board returned %d cells, want 0", len(got))
	}
}

func TestFewerSimpleStepsRateHarder(t *testing.T) {
	easy := difficulty.Metrics{"unknown_count": 40, "logic_solved": 1, "hardest_technique": 0, "simple_share": 0.8}
	hard := difficulty.Metrics{"unknown_count": 40, "logic_solved": 1, "hardest_technique": 0, "simple_share": 0.2}
	if e, h := sudokuRGBActualElo(easy), sudokuRGBActualElo(hard); h <= e {
		t.Fatalf("Elo with few simple steps = %d, want above %d", h, e)
	}
}
