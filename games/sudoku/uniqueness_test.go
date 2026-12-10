package sudoku

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestGenerateProvidedCellsUniquenessAcrossGivens(t *testing.T) {
	for modeIndex, mode := range benchmarkGivens() {
		t.Run(fmt.Sprintf("%d givens", mode), func(t *testing.T) {
			rng := rand.New(rand.NewPCG(uint64(modeIndex+101), uint64(modeIndex+1001)))
			cells := GenerateProvidedCellsSeeded(mode, rng)
			if len(cells) < mode {
				t.Fatalf("generated %d clues, want >= %d", len(cells), mode)
			}

			g := newGrid(cells)
			if got := countSolutions(&g, 2); got != 1 {
				t.Fatalf("countSolutions(limit=2) = %d, want 1", got)
			}
		})
	}
}
