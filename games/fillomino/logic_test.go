package fillomino

import (
	"context"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

func TestGradeLogicSolvesGeneratedPuzzles(t *testing.T) {
	for i, mode := range eloBands[:3] {
		rng := rand.New(rand.NewPCG(uint64(i), 21))
		p, err := GeneratePuzzleSeeded(mode.Size, mode.Size, mode.MaxRegion, 0, rng)
		if err != nil {
			t.Fatal(err)
		}
		grade := gradeLogic(p.Givens, mode.MaxRegion)
		if !grade.Solved {
			t.Fatalf("%dx%d: gradeLogic did not solve a unique puzzle", mode.Size, mode.Size)
		}
		for y := range p.Solution {
			for x := range p.Solution[y] {
				if grade.Solution[y][x] != p.Solution[y][x] {
					t.Fatalf("%dx%d: cell (%d,%d) = %d, want %d", mode.Size, mode.Size, x, y, grade.Solution[y][x], p.Solution[y][x])
				}
			}
		}
	}
}

func TestGradeLogicLeavesAmbiguousPuzzleUnsolved(t *testing.T) {
	g := grid{{0, 0}, {0, 0}}
	if countSolutions(g, 3, 3) < 2 {
		t.Fatal("fixture is not ambiguous")
	}
	if gradeLogic(g, 3).Solved {
		t.Fatal("gradeLogic solved a puzzle with several solutions")
	}
}

func TestFillBottlenecksFillsChokePoint(t *testing.T) {
	g := grid{
		{3, 0, 0},
		{1, 2, 2},
	}
	s, st := newLogicSolver(g, 3)
	if !s.components(st, true) {
		t.Fatal("fixture invalid")
	}
	for i := range s.n {
		s.places[i] = 0
	}
	s.fillBottlenecks(st)
	if s.places[1] != 3 {
		t.Fatalf("places = %v, want 3 at cell 1", s.places)
	}
}

func TestLogicCountMatchesSearch(t *testing.T) {
	trials := 300
	if testing.Short() {
		trials = 40
	}
	rng := rand.New(rand.NewPCG(3, 4))
	for i := range trials {
		size := 3 + rng.IntN(3)
		maxRegion := 3 + rng.IntN(3)
		solution, _, err := generateSolution(size, size, maxRegion, rng)
		if err != nil {
			continue
		}
		givens := cloneGrid(solution)
		for y := range givens {
			for x := range givens[y] {
				if rng.IntN(100) < 65 {
					givens[y][x] = 0
				}
			}
		}
		s, st := newLogicSolver(givens, maxRegion)
		budget := math.MaxInt
		got := s.count(st, 3, &budget)
		if want := countSolutions(givens, maxRegion, 3); got != want {
			t.Fatalf("trial %d: logic count %d, search count %d\n%v", i, got, want, givens)
		}
	}
}

func TestSpawnEloRatesByPuzzleNotTarget(t *testing.T) {
	for _, elo := range []difficulty.Elo{300, 1500, 2100} {
		_, report, err := spawnElo(context.Background(), "rates", elo)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := report.Metrics["target_ratio"]; ok {
			t.Fatal("report still carries the generator's target ratio")
		}
		if report.Metrics["logic_solved"] != 1 || report.Metrics["solution_count"] != 1 {
			t.Fatalf("Elo %d: metrics %+v", elo, report.Metrics)
		}
		if delta := math.Abs(float64(report.ActualElo - elo)); delta > 150 {
			t.Fatalf("Elo %d: actual %d", elo, report.ActualElo)
		}
	}
}

func TestGradeLogicSolvedImpliesUnique(t *testing.T) {
	trials := 3000
	if testing.Short() {
		trials = 200
	}
	rng := rand.New(rand.NewPCG(13, 17))
	for i := range trials {
		size := 3 + rng.IntN(3)
		maxRegion := 3 + rng.IntN(4)
		solution, _, err := generateSolution(size, size, maxRegion, rng)
		if err != nil {
			continue
		}
		givens := cloneGrid(solution)
		blank := 40 + rng.IntN(50)
		for y := range givens {
			for x := range givens[y] {
				if rng.IntN(100) < blank {
					givens[y][x] = 0
				}
			}
		}
		grade := gradeLogic(givens, maxRegion)
		count := countSolutions(givens, maxRegion, 2)
		if grade.Solved && count != 1 {
			t.Fatalf("trial %d: logic solved a puzzle with %d solutions\n%v", i, count, givens)
		}
	}
}
