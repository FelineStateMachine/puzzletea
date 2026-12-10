package nonogram

import (
	"context"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"
)

func matchesLine(possibility, line []cellState) bool {
	for i, p := range possibility {
		if line[i] != cellUnknown && line[i] != p {
			return false
		}
	}
	return true
}

// bruteForceLine is the enumerate-and-intersect line solver propagateLine replaced.
func bruteForceLine(line []cellState, hint []int) ([]cellState, bool) {
	var fit [][]cellState
	for _, p := range generateLinePossibilities(len(line), hint) {
		if matchesLine(p, line) {
			fit = append(fit, p)
		}
	}
	if len(fit) == 0 {
		return nil, false
	}
	out := make([]cellState, len(line))
	for i := range line {
		out[i] = fit[0][i]
		for _, p := range fit[1:] {
			if p[i] != out[i] {
				out[i] = cellUnknown
				break
			}
		}
	}
	return out, true
}

func TestPropagateLineMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	trials := 20000
	if testing.Short() {
		trials = 3000
	}
	for range trials {
		n := 1 + rng.IntN(12)
		solution := make([]cellState, n)
		for i := range solution {
			solution[i] = cellEmpty
			if rng.IntN(2) == 0 {
				solution[i] = cellFilled
			}
		}
		hint := lineHint(solution)
		// Reveal some cells, sometimes wrongly, to exercise contradictions.
		line := make([]cellState, n)
		for i := range line {
			switch rng.IntN(5) {
			case 0:
				line[i] = solution[i]
			case 1:
				line[i] = cellState(1 + rng.IntN(2))
			}
		}
		got, gotOK := propagateLine(line, hint)
		want, wantOK := bruteForceLine(line, hint)
		if gotOK != wantOK || fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("line %v hint %v: got %v,%v want %v,%v", line, hint, got, gotOK, want, wantOK)
		}
	}
}

func lineHint(line []cellState) []int {
	var hint []int
	run := 0
	for _, c := range line {
		if c == cellFilled {
			run++
			continue
		}
		if run > 0 {
			hint = append(hint, run)
			run = 0
		}
	}
	if run > 0 {
		hint = append(hint, run)
	}
	if hint == nil {
		hint = []int{0}
	}
	return hint
}

func TestGradeLineSolveImpliesUnique(t *testing.T) {
	seeds := 30
	if testing.Short() {
		seeds = 8
	}
	mode := NewMode(10, 10, 0.5)
	solved := 0
	for i := range seeds {
		rng := rand.New(rand.NewPCG(uint64(i), 7))
		hints := generateTomography(newGrid(generateRandomStateSeeded(10, 10, 0.5, rng)))
		grade := gradeLineSolve(hints, mode.Width, mode.Height)
		if !grade.Solved {
			continue
		}
		solved++
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		n := countSolutions(hints, mode.Width, mode.Height, 2, ctx)
		cancel()
		if n != 1 {
			t.Fatalf("seed %d: line-solvable puzzle has %d solutions", i, n)
		}
	}
	if solved == 0 {
		t.Fatal("no line-solvable puzzle in sample")
	}
}

func TestGradeLineSolveStallsOnAmbiguousPuzzle(t *testing.T) {
	// A 2x2 diagonal has two solutions, so line reasoning cannot finish it.
	hints := Hints{rows: TomographyDefinition{{1}, {1}}, cols: TomographyDefinition{{1}, {1}}}
	if grade := gradeLineSolve(hints, 2, 2); grade.Solved {
		t.Fatalf("ambiguous puzzle reported line-solvable: %+v", grade)
	}
}

func TestSpawnEloIsLineSolvable(t *testing.T) {
	modes := []int{0, 3, 6}
	if !testing.Short() {
		modes = []int{0, 3, 6, 8, 9}
	}
	for _, i := range modes {
		mode := eloBands[i]
		for _, seed := range []string{"a", "b"} {
			_, report, err := mode.generateElo(context.Background(), seed, 1500)
			if err != nil {
				t.Fatal(err)
			}
			if report.Metrics["line_solvable"] != 1 {
				t.Fatalf("%s seed %s: Elo puzzle not line-solvable", fmt.Sprintf("%dx%d/%.2f", mode.Width, mode.Height, mode.Density), seed)
			}
		}
	}
}

func TestCountLinePossibilitiesMatchesEnumeration(t *testing.T) {
	for n := 1; n <= 14; n++ {
		for _, hint := range [][]int{{0}, {1}, {2, 1}, {1, 1, 1}, {3, 2}, {1, 2, 1, 1}, {n}} {
			if got, want := countLinePossibilities(n, hint), len(generateLinePossibilities(n, hint)); got != want {
				t.Fatalf("n=%d hint=%v: got %d want %d", n, hint, got, want)
			}
		}
	}
}
