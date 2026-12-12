package netwalk

import (
	"math/rand/v2"
	"testing"
)

func benchmarkPuzzles(b *testing.B) []Puzzle {
	b.Helper()
	var puzzles []Puzzle
	for _, band := range eloBands {
		for seed := range uint64(4) {
			p, err := GenerateSeededWithDensity(band.Size, band.MaxFill, band.Profile, rand.New(rand.NewPCG(seed, 7)))
			if err != nil {
				b.Fatal(err)
			}
			puzzles = append(puzzles, p)
		}
	}
	return puzzles
}

func BenchmarkCountSolutions(b *testing.B) {
	puzzles := benchmarkPuzzles(b)
	b.ResetTimer()
	for b.Loop() {
		for _, p := range puzzles {
			countSolutions(p, 2)
		}
	}
}

func BenchmarkDeducePuzzle(b *testing.B) {
	puzzles := benchmarkPuzzles(b)
	b.ResetTimer()
	for b.Loop() {
		for _, p := range puzzles {
			deducePuzzle(p)
		}
	}
}
