package sudokurgb

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestRemovalBreaksUniquenessMatchesCountSolutions(t *testing.T) {
	checked, breaking := 0, 0
	for i := range 24 {
		rng := rand.New(rand.NewPCG(uint64(i), 99))
		g := newGrid(GenerateProvidedCellsSeeded(minProvided+i, rng))
		search, ok := newSearcher(&g)
		if !ok {
			t.Fatalf("puzzle %d: newSearcher failed", i)
		}
		before := search
		for y := range gridSize {
			for x := range gridSize {
				saved := g[y][x].v
				if saved == 0 {
					continue
				}
				got := search.removalBreaksUniqueness(pos{x: x, y: y}, saved)
				if !sameSearchState(&search, &before) {
					t.Fatalf("puzzle %d: removalBreaksUniqueness changed the searcher at (%d,%d)", i, x, y)
				}
				g[y][x].v = 0
				want := countSolutions(&g, 2) != 1
				g[y][x].v = saved
				if got != want {
					t.Fatalf("puzzle %d: removalBreaksUniqueness(%d,%d) = %v, countSolutions says %v", i, x, y, got, want)
				}
				checked++
				if got {
					breaking++
				}
			}
		}
	}
	if breaking == 0 || breaking == checked {
		t.Fatalf("want both outcomes, got %d breaking of %d", breaking, checked)
	}
}

// sameSearchState compares quotas and the set of empty cells; count may
// reorder the empty list.
func sameSearchState(a, b *searcher) bool {
	if a.state != b.state || a.n != b.n {
		return false
	}
	var inA, inB [cellCount]bool
	for i := range a.n {
		inA[a.empty[i]] = true
		inB[b.empty[i]] = true
	}
	return inA == inB
}

func TestSwapIndexFindsAlternateSolutions(t *testing.T) {
	total := 0
	for i := range 16 {
		solution := newGrid(nil)
		if !fillGridSeeded(&solution, rand.New(rand.NewPCG(uint64(i), 5))) {
			t.Fatalf("grid %d: fill failed", i)
		}
		for _, swap := range newSwapIndex(&solution) {
			var cells []int
			for c := range cellCount {
				var only cellSet
				only.add(c)
				if swap.and(only) == only {
					cells = append(cells, c)
				}
			}
			if len(cells) != 4 {
				t.Fatalf("grid %d: swap covers %d cells, want 4", i, len(cells))
			}
			sum := solution[cells[0]/gridSize][cells[0]%gridSize].v + solution[cells[1]/gridSize][cells[1]%gridSize].v
			alt := solution
			for _, c := range cells {
				alt[c/gridSize][c%gridSize].v = sum - solution[c/gridSize][c%gridSize].v
			}
			if alt == solution || !isSolvedWith(alt, analyzeGrid(alt)) {
				t.Fatalf("grid %d: swap %v does not give another solution", i, cells)
			}
			total++
		}
	}
	if total == 0 {
		t.Fatal("no swaps found")
	}
}

func TestCountSolutionsCapsAtLimit(t *testing.T) {
	var g grid
	for _, limit := range []int{1, 2, 5} {
		if got := countSolutions(&g, limit); got != limit {
			t.Fatalf("countSolutions(empty, %d) = %d, want %d", limit, got, limit)
		}
	}
}

func BenchmarkGenerateProvidedCellsSeeded(b *testing.B) {
	for _, givens := range []int{40, 30, 24} {
		b.Run(fmt.Sprintf("%d givens", givens), func(b *testing.B) {
			for i := range b.N {
				GenerateProvidedCellsSeeded(givens, rand.New(rand.NewPCG(uint64(i%16), 7)))
			}
		})
	}
}
