package hitori

import (
	"context"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestGradeLogicSolvesGeneratedPuzzles(t *testing.T) {
	for _, mode := range eloBands {
		for seed := range 4 {
			rng := rand.New(rand.NewPCG(uint64(seed), uint64(mode.Size)))
			puzzle, err := GenerateSeededContext(context.Background(), mode.Size, mode.BlackRatio, rng)
			if err != nil {
				t.Fatal(err)
			}
			if grade := newLogicSolver(puzzle).gradeLogic(); !grade.Solved {
				t.Fatalf("%dx%d seed %d: technique solver stuck on\n%s", mode.Size, mode.Size, seed, puzzle)
			}
		}
	}
}

func TestGradeLogicUsesSandwich(t *testing.T) {
	// The 2 in the top row sits between two 1s, so it stays unshaded
	// before anything else is known.
	puzzle := newGrid("121\n213\n332")
	s := newLogicSolver(puzzle)
	st := make([]solverState, 9)
	toWhite, toBlack := s.deduce(st, techSandwich)
	if len(toBlack) != 0 || !slices.Contains(toWhite, 1) {
		t.Fatalf("sandwich deduced white %v black %v, want white to include cell 1", toWhite, toBlack)
	}
}

func TestCountSolutionsCountsExtraShading(t *testing.T) {
	// No number repeats, so leaving every cell unshaded solves it, and so
	// does shading any single cell.
	puzzle := newGrid("123\n231\n312")
	if got := countPuzzleSolutionsContext(context.Background(), puzzle, 3, 3); got != 3 {
		t.Fatalf("count = %d, want 3 (capped)", got)
	}
}
