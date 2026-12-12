package fillomino

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

// BenchmarkSpawnEloAccuracy generates puzzles across each band's Elo range
// and reports how often they land within tolerance, the mean miss, and the
// share with a unique solution, alongside the time per puzzle.
func BenchmarkSpawnEloAccuracy(b *testing.B) {
	const targets = 12
	for i, mode := range eloBands {
		low := difficulty.Elo(i * int(difficulty.SoftCapElo) / len(eloBands))
		b.Run(fmt.Sprintf("%dx%d", mode.Size, mode.Size), func(b *testing.B) {
			n, hits, unique, gap := 0, 0, 0, 0.0
			for b.Loop() {
				for k := range targets {
					elo := low + difficulty.Elo(50+k*500/targets)
					_, report, err := mode.generateElo(context.Background(), fmt.Sprintf("bench-%d-%d", n, k), elo)
					if err != nil {
						b.Fatal(err)
					}
					miss := math.Abs(float64(report.ActualElo - elo))
					gap += miss
					if miss <= fillominoEloTolerance {
						hits++
					}
					if report.Metrics["solution_count"] == 1 {
						unique++
					}
				}
				n++
			}
			total := float64(n * targets)
			b.ReportMetric(float64(hits)/total, "hit-rate")
			b.ReportMetric(gap/total, "mean-miss")
			b.ReportMetric(float64(unique)/total, "unique")
			b.ReportMetric(float64(b.Elapsed().Milliseconds())/total, "ms/puzzle")
		})
	}
}

func BenchmarkGenerateSolution(b *testing.B) {
	for _, mode := range eloBands {
		b.Run(fmt.Sprintf("%dx%d", mode.Size, mode.Size), func(b *testing.B) {
			rng := rand.New(rand.NewPCG(1, 2))
			b.ReportAllocs()
			for b.Loop() {
				if _, err := generateSolvedGrid(mode.Size, mode.Size, mode.MaxRegion, rng); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
