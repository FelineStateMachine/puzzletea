package takuzu

import (
	"math/rand/v2"
	"testing"
)

// lineMasks encodes a row like "01.1.." as one and zero bitmasks.
func lineMasks(row string) (one, zero uint16) {
	for i, c := range row {
		switch c {
		case '1':
			one |= 1 << i
		case '0':
			zero |= 1 << i
		}
	}
	return one, zero
}

func TestDeduceEachTechnique(t *testing.T) {
	tests := []struct {
		name     string
		tech     technique
		done     string // a finished row 0, if any
		line     string
		wantLine string // line after the deduction
	}{
		{name: "pair", tech: techPair, line: ".11...", wantLine: "0110.."},
		{name: "sandwich", tech: techSandwich, line: "0.0...", wantLine: "010..."},
		{name: "balance", tech: techBalance, line: "10101.", wantLine: "101010"},
		{name: "line analysis", tech: techLineAnalysis, line: "0....0", wantLine: "01..10"},
		{name: "duplicate", tech: techDuplicate, done: "010110", line: "0101..", wantLine: "010101"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newLineSolver(6)
			var st solverState
			if tt.done != "" {
				st.rowOne[0], st.rowZero[0] = lineMasks(tt.done)
			}
			one, zero := lineMasks(tt.line)
			for easier := range tt.tech {
				if o, z := s.deduce(&st, easier, true, one, zero); o|z != 0 {
					t.Fatalf("easier technique %s already deduces %06b/%06b", techniqueNames[easier], o, z)
				}
			}
			forcedOne, forcedZero := s.deduce(&st, tt.tech, true, one, zero)
			wantOne, wantZero := lineMasks(tt.wantLine)
			if one|forcedOne != wantOne || zero|forcedZero != wantZero {
				t.Fatalf("deduce = ones %06b zeros %06b, want line %q", one|forcedOne, zero|forcedZero, tt.wantLine)
			}
		})
	}
}

// TestGradeLogicMatchesSolution checks that the grader fills only values of
// the unique solution and finishes generated puzzles without guessing.
func TestGradeLogicMatchesSolution(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 11))
	for range 20 {
		complete := generateCompleteSeeded(8, rng)
		puzzle, _ := generatePuzzleSeeded(complete, 8, 0.4, rng)
		s := newLineSolver(8)
		st, _ := s.stateFromGrid(puzzle)
		for !s.solved(&st) {
			progressed := false
			for tech := range techCount {
				if s.applyTechnique(&st, tech) > 0 {
					progressed = true
					break
				}
			}
			if !progressed {
				t.Fatalf("technique solver stuck on\n%s", puzzle)
			}
		}
		want, _ := s.stateFromGrid(complete)
		if st != want {
			t.Fatalf("technique solver result differs from the solution of\n%s", puzzle)
		}
		if grade := s.gradeLogic(puzzle); !grade.Solved {
			t.Fatalf("gradeLogic did not solve\n%s", puzzle)
		}
	}
}
