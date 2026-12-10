package wordsearch

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

func TestSpawnEloRejectsInvalidElo(t *testing.T) {
	mode := NewMode(10, 10, 6, 3, 5, []Direction{Right, Down, DownRight})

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
	mode := NewMode(10, 10, 6, 3, 5, []Direction{Right, Down, DownRight})
	const seed = "wordsearch-deterministic"
	const elo = difficulty.Elo(1735)

	gamerA, reportA, err := mode.generateElo(context.Background(), seed, elo)
	if err != nil {
		t.Fatalf("first SpawnElo returned error: %v", err)
	}
	gamerB, reportB, err := mode.generateElo(context.Background(), seed, elo)
	if err != nil {
		t.Fatalf("second SpawnElo returned error: %v", err)
	}

	modelA := gamerA.(*Model)
	modelB := gamerB.(*Model)

	if got, want := modelA.grid.String(), modelB.grid.String(); got != want {
		t.Fatalf("grid mismatch for same seed/Elo:\n%s\n\n%s", got, want)
	}
	if !reflect.DeepEqual(modelA.words, modelB.words) {
		t.Fatalf("words mismatch for same seed/Elo:\n%#v\n\n%#v", modelA.words, modelB.words)
	}
	if !reflect.DeepEqual(reportA, reportB) {
		t.Fatalf("report mismatch for same seed/Elo:\n%#v\n\n%#v", reportA, reportB)
	}
}

func TestSpawnEloPopulatesDifficultyReport(t *testing.T) {
	mode := NewMode(10, 10, 6, 3, 5, []Direction{Right, Down, DownRight})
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
		"width":             1,
		"height":            1,
		"cells":             1,
		"target_words":      1,
		"placed_words":      1,
		"success_rate":      0,
		"avg_word_length":   1,
		"max_word_length":   1,
		"unique_directions": 1,
		"occupied_cells":    1,
		"density":           0,
		"attempts_per_word": 1,
		"fallback_rate":     0,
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
