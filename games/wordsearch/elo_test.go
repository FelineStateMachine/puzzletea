package wordsearch

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

func TestSpawnEloRejectsInvalidElo(t *testing.T) {
	tests := []difficulty.Elo{
		difficulty.MinElo - 1,
		difficulty.SoftCapElo + 1,
	}
	for _, elo := range tests {
		t.Run(fmt.Sprint(elo), func(t *testing.T) {
			gamer, report, err := spawnElo(context.Background(), "seed", elo)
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
	const seed = "wordsearch-deterministic"
	const elo = difficulty.Elo(1735)

	gamerA, reportA, err := spawnElo(context.Background(), seed, elo)
	if err != nil {
		t.Fatalf("first SpawnElo returned error: %v", err)
	}
	gamerB, reportB, err := spawnElo(context.Background(), seed, elo)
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
	const target = difficulty.Elo(2200)

	gamer, report, err := spawnElo(context.Background(), "report-fields", target)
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
		"solution_count":    1,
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

func TestSpawnEloReachesBothEnds(t *testing.T) {
	for _, target := range []difficulty.Elo{difficulty.MinElo, 1500, difficulty.SoftCapElo} {
		total := 0
		const seeds = 6
		for i := range seeds {
			_, report, err := spawnElo(context.Background(), fmt.Sprint("ends-", i), target)
			if err != nil {
				t.Fatalf("spawnElo(%d) returned error: %v", target, err)
			}
			total += max(int(report.ActualElo-target), int(target-report.ActualElo))
		}
		if mean := total / seeds; mean > 100 {
			t.Fatalf("mean |ActualElo-%d| = %d, want <= 100", target, mean)
		}
	}
}

func TestSpecForEloSpansRatingAnchors(t *testing.T) {
	easy := wordSearchSpecForElo(difficulty.MinElo)
	if easy.width*easy.height != minEloCells || easy.wordCount != minEloWords ||
		easy.minWordLen != 3 || easy.maxWordLen != 3 || !reflect.DeepEqual(easy.allowedDirs, []Direction{Right}) {
		t.Fatalf("easiest spec = %+v, want 10x10, 4 words of length 3, Right only", easy)
	}

	hard := wordSearchSpecForElo(difficulty.SoftCapElo)
	if hard.width*hard.height != maxEloCells || hard.wordCount != maxEloWords ||
		!reflect.DeepEqual(hard.allowedDirs, selectionDirections) {
		t.Fatalf("hardest spec = %+v, want 20x20, %d words, all directions", hard, maxEloWords)
	}
}

func TestSpawnEloPlacesEachWordOnce(t *testing.T) {
	for target := difficulty.MinElo; target <= difficulty.SoftCapElo; target += 250 {
		for i := range 8 {
			gamer, report, err := spawnElo(context.Background(), fmt.Sprint("once-", i), target)
			if err != nil {
				t.Fatalf("spawnElo(%d) returned error: %v", target, err)
			}
			model := gamer.(*Model)
			for _, word := range model.words {
				if n := wordOccurrences(model.grid, word.Text, 3); n != 1 {
					t.Fatalf("Elo %d seed %d: %s appears %d times\n%s", target, i, word.Text, n, model.grid)
				}
			}
			if report.Metrics["solution_count"] != 1 {
				t.Fatalf("Elo %d seed %d: solution_count = %v, want 1", target, i, report.Metrics["solution_count"])
			}
		}
	}
}

func TestFillAvoidsRepeatingPlacedWord(t *testing.T) {
	g := createEmptyGrid(1, 7)
	placed := &wordIndex{}
	word := placeUniqueWordAt(g, placed, "CAT", 0, 0, Right)
	if word == nil {
		t.Fatal("placeUniqueWordAt returned nil on an empty grid")
	}
	g.Set(4, 0, 'C')
	g.Set(5, 0, 'A')
	fillEmptyCellsSeeded(g, placed, testRNG(1))
	if n := wordOccurrences(g, "CAT", 3); n != 1 {
		t.Fatalf("CAT appears %d times in %q", n, g)
	}
}

func TestPlacementRejectsRepeatOfPlacedWord(t *testing.T) {
	g := createEmptyGrid(1, 9)
	placed := &wordIndex{}
	if placeUniqueWordAt(g, placed, "CATS", 0, 0, Right) == nil {
		t.Fatal("placeUniqueWordAt returned nil on an empty grid")
	}
	if word, _ := tryPlaceWordSeededWithFallback(g, placed, "CAT", []Direction{Right}, 100, testRNG(2)); word != nil {
		t.Fatalf("CAT placed although CATS already contains it: %q", g)
	}
	if got := g.String(); got != "CATS     " {
		t.Fatalf("grid = %q, want rejected placement undone", got)
	}
}
