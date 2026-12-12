package hashiwokakero

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// bruteForceHashiCount tries every 0..2 count on every connectable pair and
// checks the result with the game's own rules.
func bruteForceHashiCount(p Puzzle, limit int) int {
	pairs := connectableIslandPairs(&p)
	counts := make([]int, len(pairs))
	total := 0
	var search func(i int)
	search = func(i int) {
		if total >= limit {
			return
		}
		if i == len(pairs) {
			q := Puzzle{Width: p.Width, Height: p.Height, Islands: p.Islands}
			for j, pair := range pairs {
				if counts[j] == 0 {
					continue
				}
				if q.WouldCross(pair.id1, pair.id2) {
					return
				}
				q.SetBridge(pair.id1, pair.id2, counts[j])
			}
			if q.IsSolved() {
				total++
			}
			return
		}
		for c := range 3 {
			counts[i] = c
			search(i + 1)
		}
	}
	search(0)
	return total
}

func TestCountHashiSolutionsMatchesBruteForce(t *testing.T) {
	trials := 150
	if testing.Short() {
		trials = 40
	}
	rng := rand.New(rand.NewPCG(5, 6))
	checked := 0
	for checked < trials {
		p := tryGenerateSeeded(5, 5, 4+rng.IntN(4), rng)
		if p == nil || len(connectableIslandPairs(p)) > 10 {
			continue
		}
		checked++
		got := countHashiSolutions(*p, 5)
		want := bruteForceHashiCount(*p, 5)
		if got != want {
			t.Fatalf("trial %d: count = %d, brute force = %d: %+v", checked, got, want, p.Islands)
		}
	}
}

func TestEdgesCross(t *testing.T) {
	islands := []Island{{ID: 0, X: 0, Y: 2}, {ID: 1, X: 4, Y: 2}, {ID: 2, X: 2, Y: 0}, {ID: 3, X: 2, Y: 4}, {ID: 4, X: 4, Y: 4}}
	h := hashiEdge{a: 0, b: 1}
	v := hashiEdge{a: 2, b: 3}
	touch := hashiEdge{a: 1, b: 4} // shares island 1 with h
	if !edgesCross(islands, h, v) || !edgesCross(islands, v, h) {
		t.Fatal("crossing edges not detected")
	}
	if edgesCross(islands, h, touch) {
		t.Fatal("edges sharing an endpoint reported as crossing")
	}
}

func TestGeneratedPuzzlesHaveUniqueSolution(t *testing.T) {
	modes := []int{0, 4, 8}
	seeds := 3
	if !testing.Short() {
		modes = []int{0, 2, 4, 6, 8, 10, 11}
		seeds = 8
	}
	for _, i := range modes {
		mode := eloBands[i]
		for seed := range seeds {
			p, err := GeneratePuzzleSeeded(mode, rand.New(rand.NewPCG(uint64(i), uint64(seed))))
			if err != nil {
				t.Fatal(err)
			}
			if n := countHashiSolutions(p, 2); n != 1 {
				t.Fatalf("%s seed %d: %d solutions, want 1", fmt.Sprintf("%dx%d/%d-%d", mode.Width, mode.Height, mode.MinIslands, mode.MaxIslands), seed, n)
			}
		}
	}
}

func TestSolverNodeLimitAborts(t *testing.T) {
	square := Puzzle{Width: 3, Height: 3, Islands: []Island{
		{ID: 0, X: 0, Y: 0, Required: 3},
		{ID: 1, X: 2, Y: 0, Required: 3},
		{ID: 2, X: 0, Y: 2, Required: 3},
		{ID: 3, X: 2, Y: 2, Required: 3},
	}}
	if got := countHashiSolutions(square, 10); got != 2 {
		t.Fatalf("unbounded count = %d, want 2", got)
	}
	if got, ok := countHashiSolutionsBounded(square, 10); !ok || got != 2 {
		t.Fatalf("bounded count = %d ok=%v, want 2 ok=true", got, ok)
	}

	s := newHashiSolver(square)
	s.maxNodes = 1
	s.run(10)
	if !s.aborted {
		t.Fatal("expected a one-node budget to abort a branching search")
	}
}
