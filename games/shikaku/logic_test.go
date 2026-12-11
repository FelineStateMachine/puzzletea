package shikaku

import (
	"context"
	"math/rand/v2"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

func TestGradeLogicSolvesOnlyUniquePuzzles(t *testing.T) {
	for _, mode := range eloBands {
		for seed := range 40 {
			rng := rand.New(rand.NewPCG(uint64(seed), uint64(mode.Width)))
			grid := makeUncoveredGenerationGrid(mode.Width, mode.Height)
			var parts []genRect
			if !partitionGrid(grid, mode.Width, mode.Height, mode.MaxRectSize, &parts, rng) {
				continue
			}
			puzzle := placeClues(mode.Width, mode.Height, parts, rng)
			if puzzle == nil {
				continue
			}
			unique := countShikakuSolutions(*puzzle, 2) == 1
			if gradeShikakuLogic(*puzzle).Solved && !unique {
				t.Fatalf("%dx%d seed %d: technique solver solved a puzzle with several solutions", mode.Width, mode.Height, seed)
			}
		}
	}
}

func TestCountShikakuSolutionsFindsBothPairs(t *testing.T) {
	puzzle := Puzzle{Width: 2, Height: 2, Clues: []Clue{
		{ID: 0, X: 0, Y: 0, Value: 2},
		{ID: 1, X: 1, Y: 1, Value: 2},
	}}
	if got := countShikakuSolutions(puzzle, 3); got != 2 {
		t.Fatalf("count = %d, want 2", got)
	}
	if gradeShikakuLogic(puzzle).Solved {
		t.Fatal("technique solver solved an ambiguous puzzle")
	}
}

func TestSpawnEloReachesBothEnds(t *testing.T) {
	for _, seed := range []string{"ends-a", "ends-b"} {
		_, easy, err := spawnElo(context.Background(), seed, 0)
		if err != nil {
			t.Fatal(err)
		}
		if easy.ActualElo > 100 {
			t.Errorf("seed %q: Elo 0 request rated %d, want at most 100", seed, easy.ActualElo)
		}
		_, hard, err := spawnElo(context.Background(), seed, difficulty.SoftCapElo)
		if err != nil {
			t.Fatal(err)
		}
		if hard.ActualElo < difficulty.SoftCapElo-250 {
			t.Errorf("seed %q: Elo %d request rated %d, want at least %d",
				seed, difficulty.SoftCapElo, hard.ActualElo, difficulty.SoftCapElo-250)
		}
		if hard.Metrics["solution_count"] != 1 {
			t.Errorf("seed %q: hard puzzle has %v solutions", seed, hard.Metrics["solution_count"])
		}
	}
}
