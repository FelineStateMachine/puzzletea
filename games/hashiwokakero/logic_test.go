package hashiwokakero

import (
	"math/rand/v2"
	"testing"
)

func TestGradeHashiLogicSolvesForcedPuzzle(t *testing.T) {
	p := Puzzle{Width: 3, Height: 3, Islands: []Island{
		{ID: 0, X: 0, Y: 0, Required: 2},
		{ID: 1, X: 2, Y: 0, Required: 4},
		{ID: 2, X: 2, Y: 2, Required: 2},
	}}
	grade := gradeHashiLogic(p)
	if !grade.Solved {
		t.Fatalf("grade = %+v, want solved", grade)
	}
	if grade.Hardest > techLimit {
		t.Fatalf("hardest = %s, want count techniques only", techniqueNames[grade.Hardest])
	}
}

func TestGradeHashiLogicUsesIsolation(t *testing.T) {
	p := Puzzle{Width: 3, Height: 3, Islands: []Island{
		{ID: 0, X: 0, Y: 0, Required: 1},
		{ID: 1, X: 2, Y: 0, Required: 1},
		{ID: 2, X: 0, Y: 2, Required: 2},
		{ID: 3, X: 2, Y: 2, Required: 2},
	}}
	if n := countHashiSolutions(p, 2); n != 1 {
		t.Fatalf("solutions = %d, want 1", n)
	}
	grade := gradeHashiLogic(p)
	if !grade.Solved || grade.Uses[techIsolation] == 0 {
		t.Fatalf("grade = %+v, want solved with isolation", grade)
	}
}

func TestGradeHashiLogicSolvedImpliesUnique(t *testing.T) {
	rng := rand.New(rand.NewPCG(11, 12))
	for range 300 {
		p := tryGenerateSeeded(6, 6, 5+rng.IntN(9), rng)
		if p == nil {
			continue
		}
		grade := gradeHashiLogic(*p)
		if n := countHashiSolutions(*p, 2); grade.Solved && n != 1 {
			t.Fatalf("logic solved a puzzle with %d solutions: %+v", n, p.Islands)
		}
	}
}
