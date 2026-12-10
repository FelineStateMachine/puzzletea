package legacypreset

import "testing"

func TestEloMatchesNormalizedNames(t *testing.T) {
	tests := []struct {
		game, preset string
		want         int
		ok           bool
	}{
		{"Sudoku", "Easy", 600, true},
		{"sudoku", "  DIABOLICAL ", 3000, true},
		{"Nonogram", "Massive", 2900, true},
		{"Fillomino", "medium-8x8", 1300, true},
		{"Takuzu+", "Very Hard", 2500, true},
		{"Sudoku", "Sudoku", 0, false},
		{"Unknown", "Easy", 0, false},
	}
	for _, tt := range tests {
		got, ok := Elo(tt.game, tt.preset)
		if ok != tt.ok || int(got) != tt.want {
			t.Fatalf("Elo(%q, %q) = %d, %v; want %d, %v", tt.game, tt.preset, got, ok, tt.want, tt.ok)
		}
	}
}
