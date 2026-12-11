package nurikabe

import (
	"context"
	"math/rand/v2"
	"testing"
)

func TestGradeLogicSolvesUniquePuzzleWithEasyTechniques(t *testing.T) {
	grade := gradeLogic(uniquePuzzleFixture())
	if !grade.Solved {
		t.Fatal("gradeLogic did not solve the unique fixture")
	}
	if grade.Hardest > techSeaExit {
		t.Fatalf("hardest technique = %s, want a basic technique", techniqueNames[grade.Hardest])
	}
	if grade.Uses[techContradiction] != 0 {
		t.Fatalf("contradiction uses = %d, want 0", grade.Uses[techContradiction])
	}
}

func TestGradeLogicLeavesAmbiguousPuzzleUnsolved(t *testing.T) {
	p := Puzzle{Width: 2, Height: 2, Clues: makeClues(
		[]int{2, 0},
		[]int{0, 0},
	)}
	if gradeLogic(p).Solved {
		t.Fatal("gradeLogic solved a puzzle with two solutions")
	}
}

func TestGradeLogicSolvedImpliesUnique(t *testing.T) {
	for i, mode := range eloBands[:3] {
		rng := rand.New(rand.NewPCG(uint64(i), 11))
		puzzles, err := generateUniquePuzzles(context.Background(), mode, rng, 4, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range puzzles {
			if !gradeLogic(p).Solved {
				continue
			}
			count, _, err := CountSolutionsContext(context.Background(), p, 2, 5000000)
			if err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("logic-solved %dx%d puzzle has %d solutions", mode.Width, mode.Height, count)
			}
		}
	}
}

func TestMarkSeaCutsKeepsSeaConnected(t *testing.T) {
	p := Puzzle{Width: 3, Height: 3, Clues: makeClues(
		[]int{0, 0, 0},
		[]int{0, 0, 0},
		[]int{0, 0, 0},
	)}
	s := newFlatSolver(p)
	g := []cellState{
		seaCell, unknownCell, seaCell,
		islandCell, islandCell, islandCell,
		unknownCell, unknownCell, unknownCell,
	}
	s.toSea = s.toSea[:0]
	s.markSeaCuts(g, 2)
	if len(s.toSea) != 1 || s.toSea[0] != 1 {
		t.Fatalf("toSea = %v, want [1]", s.toSea)
	}
}

func TestMarkSharedCornersSeasDiagonalOfLastCell(t *testing.T) {
	p := Puzzle{Width: 3, Height: 3, Clues: makeClues(
		[]int{2, 0, 0},
		[]int{0, 0, 0},
		[]int{0, 0, 0},
	)}
	s := newFlatSolver(p)
	g := []cellState{
		islandCell, unknownCell, unknownCell,
		unknownCell, unknownCell, unknownCell,
		unknownCell, unknownCell, unknownCell,
	}
	if !s.computeIslands(g) {
		t.Fatal("computeIslands failed")
	}
	s.toSea = s.toSea[:0]
	s.markSharedCorners(g)
	if len(s.toSea) != 1 || s.toSea[0] != 4 {
		t.Fatalf("toSea = %v, want [4]", s.toSea)
	}
}
