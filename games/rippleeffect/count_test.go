package rippleeffect

import (
	"math/rand/v2"
	"testing"
)

// plainCount is the search without cage-level pruning: branch on the cell
// with the fewest candidates and validate full grids.
func plainCount(geo *geometry, state grid, limit int) int {
	best, bestCands, found := point{}, []int(nil), false
	for y := range geo.height {
		for x := range geo.width {
			if state[y][x] != 0 {
				continue
			}
			c := candidatesForCell(geo, state, point{x: x, y: y})
			if !found || len(c) < len(bestCands) {
				best, bestCands, found = point{x: x, y: y}, c, true
			}
		}
	}
	if !found {
		if validateGridState(state, geo).solved {
			return 1
		}
		return 0
	}
	total := 0
	for _, v := range bestCands {
		state[best.y][best.x] = v
		total += plainCount(geo, state, limit-total)
		state[best.y][best.x] = 0
		if total >= limit {
			break
		}
	}
	return total
}

func TestCountSolutionsMatchesPlainSearch(t *testing.T) {
	trials := 150
	if testing.Short() {
		trials = 30
	}
	rng := rand.New(rand.NewPCG(11, 12))
	profile := defaultGenerationProfile(4)
	for i := range trials {
		size := 4 + rng.IntN(2)
		geo, err := buildGeometry(size, size, generateCages(size, size, 4, profile, rng))
		if err != nil {
			t.Fatal(err)
		}
		solution, ok := generateSolution(geo, rng)
		if !ok {
			continue
		}
		givens := cloneGrid(solution)
		for y := range givens {
			for x := range givens[y] {
				if rng.IntN(100) < 70 {
					givens[y][x] = 0
				}
			}
		}
		got := countSolutions(geo, givens, 4)
		want := plainCount(geo, cloneGrid(givens), 4)
		if got != want {
			t.Fatalf("trial %d: count = %d, plain search = %d", i, got, want)
		}
	}
}

func candidatesForCell(geo *geometry, state grid, cell point) []int {
	cageIdx := geo.cageGrid[cell.y][cell.x]
	size := geo.cageSizes[cageIdx]
	candidates := make([]int, 0, size)
	for value := 1; value <= size; value++ {
		if valueAllowed(geo, state, cell, value) {
			candidates = append(candidates, value)
		}
	}
	return candidates
}
