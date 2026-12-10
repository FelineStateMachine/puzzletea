package nurikabe

import (
	"math/rand/v2"
	"testing"
)

// bruteForceCount enumerates every sea/island assignment of a tiny puzzle.
func bruteForceCount(p Puzzle) int {
	n := p.Width * p.Height
	count := 0
	g := newGrid(p.Width, p.Height, seaCell)
	for mask := range 1 << n {
		clueOnSea := false
		for i := range n {
			y, x := i/p.Width, i%p.Width
			g[y][x] = seaCell
			if mask&(1<<i) != 0 {
				g[y][x] = islandCell
			} else if p.Clues[y][x] > 0 {
				clueOnSea = true
			}
		}
		// isSolvedGrid treats clue cells as island, so skip masks that would
		// double count them.
		if !clueOnSea && isSolvedGrid(g, p.Clues) {
			count++
		}
	}
	return count
}

func TestSolverMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 8))
	checked := 0
	for range 1500 {
		w, h := 2+rng.IntN(3), 2+rng.IntN(3)
		if w*h > 12 {
			h = 12 / w
		}
		clues := make(clueGrid, h)
		for y := range h {
			clues[y] = make([]int, w)
		}
		for range 1 + rng.IntN(4) {
			clues[rng.IntN(h)][rng.IntN(w)] = 1 + rng.IntN(5)
		}
		p := Puzzle{Width: w, Height: h, Clues: clues}
		if validateClues(p.Clues, w, h) != nil {
			continue
		}
		want := bruteForceCount(p)
		got, _, err := CountSolutions(p, 1<<20, 1<<20)
		if err != nil {
			t.Fatalf("CountSolutions error: %v", err)
		}
		if got != want {
			t.Fatalf("%dx%d clues %v: solver found %d solutions, brute force %d", w, h, clues, got, want)
		}
		checked++
	}
	if checked < 500 {
		t.Fatalf("only %d puzzles checked", checked)
	}
}
