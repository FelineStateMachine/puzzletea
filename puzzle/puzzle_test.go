package puzzle

import "testing"

func TestNormalizeName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "Word Search", want: "word search"},
		{input: "lights-out", want: "lights out"},
		{input: "word_search", want: "word search"},
		{input: "  Sudoku  ", want: "sudoku"},
		{input: "Sudoku   RGB", want: "sudoku rgb"},
	}

	for _, tt := range tests {
		if got := NormalizeName(tt.input); got != tt.want {
			t.Fatalf("NormalizeName(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestCanonicalIDsUseNormalizedNames(t *testing.T) {
	if got, want := CanonicalGameID("  Sudoku   RGB "), GameID("sudoku rgb"); got != want {
		t.Fatalf("CanonicalGameID() = %q, want %q", got, want)
	}
	if got, want := CanonicalVariantID("Word-Search"), VariantID("word search"); got != want {
		t.Fatalf("CanonicalVariantID() = %q, want %q", got, want)
	}
}

func TestNewDefinitionClonesInputAndFillsIDs(t *testing.T) {
	spec := DefinitionSpec{
		Name:        "Sudoku",
		Description: "Classic grid logic",
		Aliases:     []string{"classic"},
		Variants:    []VariantDef{{Title: "Sudoku", DefaultElo: 1200}},
	}
	def := NewDefinition(spec)

	spec.Aliases[0] = "changed"
	spec.Variants[0].Title = "Changed"

	if got, want := def.ID, GameID("sudoku"); got != want {
		t.Fatalf("Definition.ID = %q, want %q", got, want)
	}
	if got, want := def.Aliases[0], "classic"; got != want {
		t.Fatalf("Aliases[0] = %q, want %q", got, want)
	}
	if got, want := def.Variants[0].Title, "Sudoku"; got != want {
		t.Fatalf("Variants[0].Title = %q, want %q", got, want)
	}
	if got, want := def.Variants[0].ID, VariantID("sudoku"); got != want {
		t.Fatalf("Variants[0].ID = %q, want %q", got, want)
	}
}
