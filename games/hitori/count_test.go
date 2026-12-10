package hitori

import (
	"math/rand/v2"
	"testing"
)

// bruteForceCount enumerates every shading cell by cell, checking connectivity
// only at the end.
func bruteForceCount(puzzle grid, size, limit int) int {
	st := make([][]solverState, size)
	for y := range size {
		st[y] = make([]solverState, size)
	}
	count := 0
	var search func(pos int)
	search = func(pos int) {
		if count >= limit {
			return
		}
		if pos == size*size {
			if allWhiteConnected(stateToMarks(st, size), size) {
				count++
			}
			return
		}
		x, y := pos%size, pos/size
		if canBeWhite(puzzle, st, size, x, y) {
			st[y][x] = white
			search(pos + 1)
		}
		if canBeBlack(st, size, x, y) {
			st[y][x] = black
			search(pos + 1)
		}
		st[y][x] = unknown
	}
	search(0)
	return count
}

func TestCountPuzzleSolutionsMatchesBruteForce(t *testing.T) {
	trials := 300
	if testing.Short() {
		trials = 80
	}
	rng := rand.New(rand.NewPCG(3, 4))
	for i := range trials {
		size := 4 + rng.IntN(2)
		base := generateLatinSquareSeeded(size, rng)
		mask := generateValidMaskSeeded(size, 0.3, rng)
		puzzle := constructPuzzleSeeded(base, mask, rng)
		got := countPuzzleSolutions(puzzle, size, 5)
		want := bruteForceCount(puzzle, size, 5)
		if got != want {
			t.Fatalf("trial %d: count = %d, brute force = %d\n%v", i, got, want, puzzle)
		}
	}
}
