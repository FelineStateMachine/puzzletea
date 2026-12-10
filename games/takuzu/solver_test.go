package takuzu

import (
	"math/rand/v2"
	"testing"
)

// referenceCountSolutions is the original cell-by-cell MRV backtracker. It is
// kept as an oracle for the line-pattern solver.
func referenceCountSolutions(g grid, size, limit int) int {
	work := g.clone()
	return referenceCountSolutionsRec(work, size, limit, newLineStats(work, size))
}

func referenceCountSolutionsRec(g grid, size, limit int, stats *lineStats) int {
	choice := selectMRVCell(g, size, stats, nil)
	if choice.x < 0 {
		if hasUniqueLines(g, size) {
			return 1
		}
		return 0
	}
	if choice.count == 0 {
		return 0
	}

	total := 0
	for i := range choice.count {
		v := choice.vals[i]
		g[choice.y][choice.x] = v
		stats.apply(choice.x, choice.y, v, 1)
		total += referenceCountSolutionsRec(g, size, limit-total, stats)
		stats.apply(choice.x, choice.y, v, -1)
		g[choice.y][choice.x] = emptyCell
		if total >= limit {
			return total
		}
	}

	return total
}

func TestLineSolverMatchesReference(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 9))
	for _, size := range []int{4, 6, 8} {
		for range 40 {
			complete := generateCompleteSeeded(size, rng)
			puzzle := complete.clone()
			// Clear a random share of cells so some grids have many solutions.
			keep := 0.15 + 0.5*rng.Float64()
			for y := range size {
				for x := range size {
					if rng.Float64() > keep {
						puzzle[y][x] = emptyCell
					}
				}
			}
			for _, limit := range []int{1, 2, 50} {
				want := referenceCountSolutions(puzzle, size, limit)
				got := countSolutions(puzzle.clone(), size, limit)
				if got != want {
					t.Fatalf("size %d limit %d: got %d, want %d for\n%s", size, limit, got, want, puzzle)
				}
			}
		}
	}
}

func TestLineSolverExactCountSmallGrid(t *testing.T) {
	// Exhaustive count on an empty grid exercises branching and line distinctness.
	empty := newGrid(createEmptyState(6))
	want := referenceCountSolutions(empty, 6, 1000)
	if got := countSolutions(empty, 6, 1000); got != want {
		t.Fatalf("empty 6x6: got %d, want %d", got, want)
	}
}

func TestGeneratePuzzleMatchesReferenceUniqueness(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping slow generator test in short mode")
	}
	for seed := uint64(1); seed <= 4; seed++ {
		rng := rand.New(rand.NewPCG(seed, seed*3+7))
		complete := generateCompleteSeeded(10, rng)
		puzzle, _ := generatePuzzleSeeded(complete, 10, 0.32, rng)
		if n := referenceCountSolutions(puzzle, 10, 2); n != 1 {
			t.Fatalf("seed %d: reference solver found %d solutions, want 1", seed, n)
		}
	}
}

func TestPlacementCheckerMatchesCanPlace(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for _, size := range []int{6, 8, 10} {
		complete := generateCompleteSeeded(size, rng)
		g := complete.clone()
		for y := range size {
			for x := range size {
				if rng.IntN(2) == 0 {
					g[y][x] = emptyCell
				}
			}
		}
		checker := NewPlacementChecker(g, size)
		for y := range size {
			for x := range size {
				for _, val := range []rune{zeroCell, oneCell} {
					if got, want := checker.CanPlace(x, y, val), CanPlaceInGrid(g, size, x, y, val); got != want {
						t.Fatalf("size %d (%d,%d) %q: checker = %v, CanPlaceInGrid = %v", size, x, y, val, got, want)
					}
				}
			}
		}
	}
}
