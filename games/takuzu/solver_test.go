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

func TestLineInfoMatchesPatternScan(t *testing.T) {
	rng := rand.New(rand.NewPCG(11, 3))
	for _, size := range []int{6, 10, 16} {
		s := newLineSolver(size)
		nonEmpty := 0
		for range 2000 {
			known := sparseMask(rng) & s.full
			one := known & uint16(rng.Uint32())
			zero := known &^ one
			links := uint16(rng.Uint32()) & (s.full >> 1)
			same := links & sparseMask(rng)
			diff := links &^ same & sparseMask(rng)
			want := lineInfo{}
			and, or := s.full, uint16(0)
			for _, p := range validLinePatterns(size) {
				changes := p ^ p>>1
				if p&one != one || p&zero != 0 || changes&same != 0 || ^changes&diff != 0 {
					continue
				}
				and &= p
				or |= p
				want.count++
			}
			if want.count > 0 {
				want.forcedOne = and &^ known
				want.forcedZero = s.full &^ or &^ known
			}
			if want.count > 0 {
				nonEmpty++
			}
			if got := s.info(one, zero, same, diff); got != want {
				t.Fatalf("size %d one %b zero %b same %b diff %b: got %+v, want %+v", size, one, zero, same, diff, got, want)
			}
		}
		if nonEmpty < 200 {
			t.Fatalf("size %d: only %d of 2000 lines had a pattern", size, nonEmpty)
		}
	}
}

// sparseMask returns a random mask with about a quarter of its bits set.
func sparseMask(rng *rand.Rand) uint16 {
	r := rng.Uint32()
	return uint16(r & (r >> 16))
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

type lineStats struct {
	rowZero   []int
	rowOne    []int
	colZero   []int
	colOne    []int
	rowFilled []int
	colFilled []int
}

type mrvChoice struct {
	x, y  int
	vals  [2]rune
	count int
}

func newLineStats(g grid, size int) *lineStats {
	stats := &lineStats{
		rowZero:   make([]int, size),
		rowOne:    make([]int, size),
		colZero:   make([]int, size),
		colOne:    make([]int, size),
		rowFilled: make([]int, size),
		colFilled: make([]int, size),
	}

	for y := range size {
		for x := range size {
			val := g[y][x]
			if val == emptyCell {
				continue
			}

			stats.rowFilled[y]++
			stats.colFilled[x]++
			switch val {
			case zeroCell:
				stats.rowZero[y]++
				stats.colZero[x]++
			case oneCell:
				stats.rowOne[y]++
				stats.colOne[x]++
			}
		}
	}

	return stats
}

func (s *lineStats) apply(x, y int, val rune, delta int) {
	s.rowFilled[y] += delta
	s.colFilled[x] += delta

	switch val {
	case zeroCell:
		s.rowZero[y] += delta
		s.colZero[x] += delta
	case oneCell:
		s.rowOne[y] += delta
		s.colOne[x] += delta
	}
}

func selectMRVCell(g grid, size int, stats *lineStats, rng *rand.Rand) mrvChoice {
	choice := mrvChoice{x: -1, y: -1, count: 3}
	tieCount := 0

	for y := range size {
		for x := range size {
			if g[y][x] != emptyCell {
				continue
			}

			vals, count := cellCandidates(g, size, x, y, stats)
			if count == 0 {
				return mrvChoice{x: x, y: y}
			}

			if count < choice.count {
				choice = mrvChoice{x: x, y: y, vals: vals, count: count}
				tieCount = 1
				continue
			}

			if count == choice.count {
				tieCount++
				if rng != nil && rng.IntN(tieCount) == 0 {
					choice = mrvChoice{x: x, y: y, vals: vals, count: count}
				}
			}
		}
	}

	if choice.x < 0 {
		return mrvChoice{x: -1, y: -1, count: 0}
	}

	return choice
}

func cellCandidates(g grid, size, x, y int, stats *lineStats) ([2]rune, int) {
	var vals [2]rune
	count := 0

	if canPlaceWithStats(g, size, x, y, zeroCell, stats) {
		vals[count] = zeroCell
		count++
	}
	if canPlaceWithStats(g, size, x, y, oneCell, stats) {
		vals[count] = oneCell
		count++
	}

	return vals, count
}

func canPlace(g grid, size, x, y int, val rune) bool {
	stats := newLineStats(g, size)
	return canPlaceWithStats(g, size, x, y, val, stats)
}

func canPlaceWithStats(g grid, size, x, y int, val rune, stats *lineStats) bool {
	if g[y][x] != emptyCell {
		return false
	}

	if x >= 2 && g[y][x-1] == val && g[y][x-2] == val {
		return false
	}
	if x >= 1 && x < size-1 && g[y][x-1] == val && g[y][x+1] == val {
		return false
	}
	if x <= size-3 && g[y][x+1] == val && g[y][x+2] == val {
		return false
	}

	if y >= 2 && g[y-1][x] == val && g[y-2][x] == val {
		return false
	}
	if y >= 1 && y < size-1 && g[y-1][x] == val && g[y+1][x] == val {
		return false
	}
	if y <= size-3 && g[y+1][x] == val && g[y+2][x] == val {
		return false
	}

	half := size / 2
	switch val {
	case zeroCell:
		if stats.rowZero[y] >= half || stats.colZero[x] >= half {
			return false
		}
	case oneCell:
		if stats.rowOne[y] >= half || stats.colOne[x] >= half {
			return false
		}
	}

	if stats.rowFilled[y] == size-1 {
		for other := range size {
			if other != y && stats.rowFilled[other] == size && rowEqualWith(g[y], g[other], x, val) {
				return false
			}
		}
	}

	if stats.colFilled[x] == size-1 {
		for other := range size {
			if other != x && stats.colFilled[other] == size && colEqualWith(g, size, x, other, y, val) {
				return false
			}
		}
	}

	return true
}

func rowEqualWith(a, b []rune, overrideIdx int, overrideVal rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		av := a[i]
		if i == overrideIdx {
			av = overrideVal
		}
		if av != b[i] {
			return false
		}
	}
	return true
}

func colEqualWith(g grid, size, c1, c2, overrideRow int, overrideVal rune) bool {
	for r := range size {
		v1 := g[r][c1]
		if r == overrideRow {
			v1 = overrideVal
		}
		if v1 != g[r][c2] {
			return false
		}
	}
	return true
}

func TestRandomSolutionStopsWhenBudgetIsSpent(t *testing.T) {
	solver := newLineSolver(14)
	st := solverState{dirtyRows: solver.full, dirtyCols: solver.full}
	budget := 3
	if solver.randomSolution(&st, rand.New(rand.NewPCG(1, 2)), &budget) {
		t.Fatal("a 14x14 grid should need more than 3 search nodes")
	}
	if budget != 0 {
		t.Fatalf("budget left = %d, want 0", budget)
	}
}
