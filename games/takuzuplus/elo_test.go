package takuzuplus

import (
	"context"
	"reflect"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

func TestSpawnEloRejectsInvalidElo(t *testing.T) {
	mode := NewMode(8, 0.4, modeProfiles[1])
	tests := []difficulty.Elo{
		difficulty.MinElo - 1,
		difficulty.SoftCapElo + 1,
	}

	for _, elo := range tests {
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
	}
}

func TestSpawnEloContextCanceled(t *testing.T) {
	mode := NewMode(8, 0.4, modeProfiles[1])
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
	mode := NewMode(8, 0.4, modeProfiles[1])
	const elo = difficulty.Elo(900)
	const seed = "same-seed"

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
		t.Fatalf("reports differ for same seed and Elo:\n%#v\n%#v", reportA, reportB)
	}
}

func TestSpawnEloPopulatesDifficultyReport(t *testing.T) {
	mode := NewMode(8, 0.4, modeProfiles[1])
	const target = difficulty.Elo(1200)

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

	for _, key := range []string{
		"size",
		"clue_density",
		"solution_count",
		"logic_solved",
		"hardest_technique",
		"logic_effort",
		"uses_relation",
		"relation_count",
		"same_relations",
		"diff_relations",
		"occupied_regions",
	} {
		if _, ok := report.Metrics[key]; !ok {
			t.Fatalf("Metrics missing %q: %#v", key, report.Metrics)
		}
	}
	if report.Metrics["relation_count"] == 0 {
		t.Fatalf("relation_count = 0, want relation clues in report: %#v", report.Metrics)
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

func TestMinRelationGapMetricIgnoresUnsetSentinel(t *testing.T) {
	if got := minRelationGapMetric(relationMetrics{Total: 1, MinExistingGap: profileDistanceUnset()}); got != 0 {
		t.Fatalf("one relation: gap = %d, want 0", got)
	}
	if got := minRelationGapMetric(relationMetrics{Total: 3, MinExistingGap: 4}); got != 4 {
		t.Fatalf("three relations: gap = %d, want 4", got)
	}
}
