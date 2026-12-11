package netwalk

import (
	"math/rand/v2"
	"testing"
)

func TestCountSolutionsMatchesBruteForce(t *testing.T) {
	for seed := range uint64(20) {
		rng := rand.New(rand.NewPCG(seed, seed+1))
		p := buildTreePuzzle(3, 7+int(seed%3), legacyGenerateProfile, rng)
		scramblePuzzle(&p, rng)
		want := min(bruteForceSolutions(p), 2)
		if got := countSolutions(p, 2); got != want {
			t.Fatalf("seed %d: countSolutions = %d, want %d", seed, got, want)
		}
	}
}

func TestGeneratedPuzzlesHaveUniqueSolution(t *testing.T) {
	for _, band := range eloBands {
		for seed := range uint64(4) {
			p, err := GenerateSeededWithDensity(band.Size, band.MaxFill, band.Profile, rand.New(rand.NewPCG(seed, 7)))
			if err != nil {
				t.Fatal(err)
			}
			if got := countSolutions(p, 2); got != 1 {
				t.Fatalf("size %d seed %d: countSolutions = %d, want 1", band.Size, seed, got)
			}
		}
	}
}

func bruteForceSolutions(p Puzzle) int {
	var cells []point
	for y := range p.Size {
		for x := range p.Size {
			if isActive(p.Tiles[y][x]) {
				cells = append(cells, point{X: x, Y: y})
			}
		}
	}
	seen := make(map[string]struct{})
	var walk func(int)
	walk = func(i int) {
		if i == len(cells) {
			if analyzePuzzle(p).solved {
				seen[encodeRotationRows(p.Tiles, false)] = struct{}{}
			}
			return
		}
		c := cells[i]
		for _, rot := range uniqueRotations(p.Tiles[c.Y][c.X].BaseMask) {
			p.Tiles[c.Y][c.X].Rotation = rot
			walk(i + 1)
		}
	}
	walk(0)
	return len(seen)
}
