package difficulty

import "testing"

func TestValidateElo(t *testing.T) {
	for _, elo := range []Elo{MinElo, 600, 1200, 1800, 2400, SoftCapElo} {
		if err := ValidateElo(elo); err != nil {
			t.Fatalf("ValidateElo(%d) returned error: %v", elo, err)
		}
	}

	for _, elo := range []Elo{-1, SoftCapElo + 1} {
		if err := ValidateElo(elo); err == nil {
			t.Fatalf("ValidateElo(%d) returned nil error", elo)
		}
	}
}

func TestClampElo(t *testing.T) {
	tests := []struct {
		input Elo
		want  Elo
	}{
		{input: -100, want: MinElo},
		{input: MinElo, want: MinElo},
		{input: 1500, want: 1500},
		{input: SoftCapElo, want: SoftCapElo},
		{input: 3200, want: SoftCapElo},
	}

	for _, tt := range tests {
		if got := ClampElo(tt.input); got != tt.want {
			t.Fatalf("ClampElo(%d) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestScore01(t *testing.T) {
	tests := []struct {
		input Elo
		want  float64
	}{
		{input: -100, want: 0},
		{input: MinElo, want: 0},
		{input: 1500, want: 0.5},
		{input: SoftCapElo, want: 1},
		{input: 3200, want: 1},
	}

	for _, tt := range tests {
		if got := Score01(tt.input); got != tt.want {
			t.Fatalf("Score01(%d) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestBandSplitsRangeEvenly(t *testing.T) {
	tests := []struct {
		elo  Elo
		n    int
		want int
	}{
		{0, 1, 0},
		{3000, 1, 0},
		{0, 5, 0},
		{600, 5, 0},
		{601, 5, 1},
		{3000, 5, 4},
		{-10, 5, 0},
		{9000, 5, 4},
	}
	for _, tt := range tests {
		if got := Band(tt.elo, tt.n); got != tt.want {
			t.Fatalf("Band(%d, %d) = %d, want %d", tt.elo, tt.n, got, tt.want)
		}
	}
}

func TestCandidateCountRange(t *testing.T) {
	if got := CandidateCount(MinElo); got != 4 {
		t.Fatalf("CandidateCount(MinElo) = %d, want 4", got)
	}
	if got := CandidateCount(SoftCapElo); got != 8 {
		t.Fatalf("CandidateCount(SoftCapElo) = %d, want 8", got)
	}
}

func TestCandidateSeed(t *testing.T) {
	if got := CandidateSeed("seed", 0); got != "seed" {
		t.Fatalf("CandidateSeed(seed, 0) = %q", got)
	}
	if got := CandidateSeed("seed", 3); got != "seed\x00candidate:3" {
		t.Fatalf("CandidateSeed(seed, 3) = %q", got)
	}
}

func TestEloRNGIsSeededByGameSeedAndElo(t *testing.T) {
	a := EloRNG("game", "seed", 1200).Uint64()
	if b := EloRNG("game", "seed", 1200).Uint64(); a != b {
		t.Fatalf("EloRNG not deterministic: %d != %d", a, b)
	}
	if b := EloRNG("other", "seed", 1200).Uint64(); a == b {
		t.Fatal("EloRNG ignores game")
	}
	if b := EloRNG("game", "seed", 1250).Uint64(); a == b {
		t.Fatal("EloRNG ignores elo")
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct{ value, low, high, want float64 }{
		{-1, 0, 10, 0},
		{0, 0, 10, 0},
		{5, 0, 10, 0.5},
		{10, 0, 10, 1},
		{20, 0, 10, 1},
		{5, 10, 10, 0},
	}
	for _, tt := range tests {
		if got := Normalize(tt.value, tt.low, tt.high); got != tt.want {
			t.Fatalf("Normalize(%v, %v, %v) = %v, want %v", tt.value, tt.low, tt.high, got, tt.want)
		}
	}
}

func TestRatio(t *testing.T) {
	if got := Ratio(3, 0); got != 0 {
		t.Fatalf("Ratio(3, 0) = %v, want 0", got)
	}
	if got := Ratio(3, 4); got != 0.75 {
		t.Fatalf("Ratio(3, 4) = %v, want 0.75", got)
	}
}
