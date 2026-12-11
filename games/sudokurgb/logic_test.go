package sudokurgb

import (
	"math/rand/v2"
	"testing"
)

// solvedGrid returns a full valid grid with a fixed seed.
func solvedGrid(t *testing.T) grid {
	t.Helper()
	g := newGrid(nil)
	if !fillGridSeeded(&g, rand.New(rand.NewPCG(1, 2))) {
		t.Fatal("fill failed")
	}
	return g
}

func TestTechniquesOnSingleHouse(t *testing.T) {
	full := solvedGrid(t)

	t.Run("single", func(t *testing.T) {
		g := full
		g[0][0].v = 0
		s, _ := newLogicState(&g)
		if n := s.apply(techSingle); n != 1 || int(s.value[0]) != full[0][0].v {
			t.Fatalf("single filled %d cells, value %d, want 1 and %d", n, s.value[0], full[0][0].v)
		}
	})

	t.Run("quota fill", func(t *testing.T) {
		// Clear every cell of row 0 holding value 1: the row needs three 1s
		// and only those three cells are open.
		g := full
		for x := range gridSize {
			if g[0][x].v == 1 {
				g[0][x].v = 0
			}
		}
		s, _ := newLogicState(&g)
		if n := s.apply(techQuotaFill); n != 3 {
			t.Fatalf("quota fill filled %d cells, want 3", n)
		}
	})

	t.Run("quota lock", func(t *testing.T) {
		// Box 0 needs one 1 and can only place it in row 0, so the rest of
		// row 0 cannot hold a 1 when the row needs just one more.
		var s logicState
		for c := range cellCount {
			s.cand[c] = allValuesMask
		}
		for h := range houseCount {
			for v := 1; v <= valueCount; v++ {
				s.need[h][v] = houseQuota
			}
		}
		s.open = cellCount
		box := 2 * gridSize
		s.need[box][1] = 1
		s.need[0][1] = 1
		for _, c := range houses[box] {
			if c/gridSize != 0 {
				s.cand[c] &^= 1 << 1
			}
		}
		if n := s.lock(box, 0, 1); n != 6 {
			t.Fatalf("lock removed %d candidates, want 6", n)
		}
		for x := 3; x < gridSize; x++ {
			if s.cand[x]&(1<<1) != 0 {
				t.Fatalf("cell %d still has candidate 1", x)
			}
		}
	})
}

func TestGradeLogicSolvesGeneratedPuzzles(t *testing.T) {
	rng := rand.New(rand.NewPCG(9, 9))
	for range 5 {
		g := newGrid(GenerateProvidedCellsSeeded(30, rng))
		if grade := gradeLogic(&g); !grade.Solved {
			t.Fatalf("gradeLogic did not solve a generated puzzle: %+v", grade)
		}
	}
}
