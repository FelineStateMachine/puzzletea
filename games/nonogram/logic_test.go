package nonogram

import (
	"math/rand/v2"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

func TestOverlapLineAgreesWithFullLineSolver(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		n := 1 + rng.IntN(12)
		row := make([]rune, n)
		for i := range row {
			row[i] = emptyTile
			if rng.IntN(2) == 0 {
				row[i] = filledTile
			}
		}
		hint := generateTomography(grid{row}).rows[0]
		line := make([]cellState, n)
		for i, r := range row {
			if rng.IntN(3) != 0 {
				continue
			}
			line[i] = cellEmpty
			if r == filledTile {
				line[i] = cellFilled
			}
		}
		full, ok := propagateLine(line, hint)
		if !ok {
			t.Fatalf("propagateLine(%v, %v) failed", line, hint)
		}
		overlap, ok := overlapLine(line, hint)
		if !ok {
			t.Fatalf("overlapLine(%v, %v) failed", line, hint)
		}
		for i, v := range overlap {
			if v != cellUnknown && v != full[i] {
				t.Fatalf("overlapLine(%v, %v) = %v, full line solver says %v", line, hint, overlap, full)
			}
		}
	}
}

func TestGradeLogicProbesWhenLinesStall(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for range 2000 {
		s := generateRandomStateSeeded(10, 10, 0.4, rng)
		hints := generateTomography(newGrid(s))
		if gradeLineSolve(hints, 10, 10).Solved {
			continue
		}
		grade := gradeLogic(hints, 10, 10)
		if !grade.Solved {
			continue
		}
		if grade.Hardest != techProbe || grade.Lines[techProbe] == 0 {
			t.Fatalf("grade = %+v, want probing", grade)
		}
		if got := countSolutions(hints, 10, 10, 2, t.Context()); got != 1 {
			t.Fatalf("probe-solved puzzle has %d solutions, want 1", got)
		}
		return
	}
	t.Fatal("no probe-solvable puzzle found")
}

func TestNonogramActualEloIgnoresTargetDensity(t *testing.T) {
	metrics := difficulty.Metrics{"logic_solved": 1, "logic_effort": 40, "logic_rounds": 5, "target_density": 0.35}
	easy := nonogramActualElo(metrics)
	metrics["target_density"] = 0.7
	if got := nonogramActualElo(metrics); got != easy {
		t.Fatalf("Elo changed with target_density: %d vs %d", got, easy)
	}
	metrics["logic_effort"] = 120
	if got := nonogramActualElo(metrics); got <= easy {
		t.Fatalf("Elo %d for more effort, want above %d", got, easy)
	}
	metrics["logic_solved"] = 0
	if got := nonogramActualElo(metrics); got != difficulty.SoftCapElo {
		t.Fatalf("unsolved Elo = %d, want %d", got, difficulty.SoftCapElo)
	}
}
