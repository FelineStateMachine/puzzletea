package fillomino

import (
	"math"
	"math/rand/v2"
	"testing"
)

// bruteForceCount tries every value 1..maxValue in every empty cell and
// checks full grids with the game's own validator.
func bruteForceCount(g grid, maxValue, limit int) int {
	var empty []point
	for y := range g {
		for x := range g[y] {
			if g[y][x] == 0 {
				empty = append(empty, point{x: x, y: y})
			}
		}
	}
	total := 0
	var rec func(i int)
	rec = func(i int) {
		if total >= limit {
			return
		}
		if i == len(empty) {
			if validateGridState(g).solved {
				total++
			}
			return
		}
		for v := 1; v <= maxValue; v++ {
			g[empty[i].y][empty[i].x] = v
			rec(i + 1)
		}
		g[empty[i].y][empty[i].x] = 0
	}
	rec(0)
	return total
}

func TestCountSolutionsMatchesBruteForce(t *testing.T) {
	trials := 200
	if testing.Short() {
		trials = 12
	}
	rng := rand.New(rand.NewPCG(8, 9))
	for i := range trials {
		size := 3 + rng.IntN(2)
		maxRegion := 3 + rng.IntN(2)
		solution, _, err := generateSolution(size, size, maxRegion, rng)
		if err != nil {
			continue
		}
		givens := cloneGrid(solution)
		blanks := 0
		for y := range givens {
			for x := range givens[y] {
				if blanks < 9 && rng.IntN(100) < 60 {
					givens[y][x] = 0
					blanks++
				}
			}
		}
		got := countSolutions(givens, maxRegion, 3)
		want := bruteForceCount(cloneGrid(givens), maxRegion, 3)
		if got != want {
			t.Fatalf("trial %d: count = %d, brute force = %d\n%v", i, got, want, givens)
		}
	}
}

func TestCountSolutionsFindsChainGrowth(t *testing.T) {
	// The 4 at the top can only reach size 4 by growing along a chain of
	// empty cells; a frontier-only bound would prune every solution.
	g := grid{{0, 4, 0, 0}, {0, 0, 4, 2}, {0, 0, 0, 2}, {0, 4, 4, 4}}
	if got, want := countSolutions(g, 4, 30), bruteForceCount(cloneGrid(g), 4, 30); got != want || got == 0 {
		t.Fatalf("count = %d, brute force = %d", got, want)
	}
}

func TestKeepsUniqueMatchesCount(t *testing.T) {
	trials := 60
	if testing.Short() {
		trials = 10
	}
	rng := rand.New(rand.NewPCG(5, 6))
	for i := range trials {
		maxRegion := 4 + rng.IntN(3)
		solution, _, err := generateSolution(6, 6, maxRegion, rng)
		if err != nil {
			continue
		}
		givens := cloneGrid(solution)
		for y := range givens {
			for x := range givens[y] {
				value := givens[y][x]
				got := newLogicBoard(6, 6).keepsUnique(givens, maxRegion, point{x: x, y: y}, value, math.MaxInt)
				givens[y][x] = 0
				want := countSolutions(givens, maxRegion, 2) == 1
				if got != want {
					t.Fatalf("trial %d cell (%d,%d): keepsUnique = %v, count says %v", i, x, y, got, want)
				}
				if !got {
					givens[y][x] = value
				}
			}
		}
	}
}

func TestUniquenessCheckerMatchesFreshCheck(t *testing.T) {
	trials := 30
	if testing.Short() {
		trials = 6
	}
	rng := rand.New(rand.NewPCG(11, 12))
	for trial := range trials {
		size, maxRegion := 6+rng.IntN(3), 5+rng.IntN(3)
		solution, err := generateSolvedGrid(size, size, maxRegion, rng)
		if err != nil {
			t.Fatal(err)
		}
		givens := cloneGrid(solution)
		order := make([]point, 0, size*size)
		for y := range size {
			for x := range size {
				order = append(order, point{x: x, y: y})
			}
		}
		rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		checker := newUniquenessChecker(solution, maxRegion, order)
		fresh := newLogicBoard(size, size)
		for k, p := range order {
			got := checker.check(givens, k, removalSearchBudget)
			want := fresh.keepsUnique(givens, maxRegion, p, givens[p.y][p.x], removalSearchBudget)
			if got != want {
				t.Fatalf("trial %d step %d: checker = %v, fresh = %v", trial, k, got, want)
			}
			if got {
				givens[p.y][p.x] = 0
			}
		}
	}
}
