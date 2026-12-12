package catalog_test

import (
	"testing"

	"github.com/FelineStateMachine/puzzletea/catalog"
	"github.com/FelineStateMachine/puzzletea/puzzle"
	"github.com/FelineStateMachine/puzzletea/registry"
)

func TestValidateDefinitions(t *testing.T) {
	definitions := registry.Definitions()
	if err := catalog.Validate(definitions); err != nil {
		t.Fatalf("Validate(definitions) error = %v", err)
	}
}

func TestValidateRejectsCollisions(t *testing.T) {
	def := func(id, name string, aliases ...string) puzzle.Definition {
		return puzzle.NewDefinition(puzzle.DefinitionSpec{ID: puzzle.GameID(id), Name: name, Aliases: aliases})
	}
	tests := map[string][]puzzle.Definition{
		"duplicate id":                 {def("same", "Alpha"), def("same", "Beta")},
		"name after an alias":          {def("", "Alpha", "beta"), def("", "Beta")},
		"alias after a canonical name": {def("", "Beta"), def("", "Alpha", "beta")},
	}
	for name, defs := range tests {
		if err := catalog.Validate(defs); err == nil {
			t.Errorf("%s: Validate returned nil error", name)
		}
	}
}

func TestResolveSupportsCanonicalNamesAndAliases(t *testing.T) {
	idx := catalog.MustBuild(registry.Definitions())
	tests := []struct {
		input string
		want  string
	}{
		{input: "Sudoku", want: "Sudoku"},
		{input: "ripeto", want: "Sudoku RGB"},
		{input: "fillomino", want: "Fillomino"},
		{input: "hashi", want: "Hashiwokakero"},
		{input: "lights", want: "Lights Out"},
		{input: "network", want: "Netwalk"},
		{input: "ripple", want: "Ripple Effect"},
		{input: "spell", want: "Spell Puzzle"},
		{input: "wordsearch", want: "Word Search"},
	}

	for _, tt := range tests {
		def, ok := idx.Resolve(tt.input)
		if !ok {
			t.Fatalf("Resolve(%q) returned !ok", tt.input)
		}
		if def.Name != tt.want {
			t.Fatalf("Resolve(%q).Name = %q, want %q", tt.input, def.Name, tt.want)
		}
	}
}

func TestDefinitionsAndNamesPreserveRegistryOrder(t *testing.T) {
	definitions := registry.Definitions()
	idx := catalog.MustBuild(definitions)
	names := idx.Names()
	if len(names) != len(definitions) {
		t.Fatalf("len(Names()) = %d, want %d", len(names), len(definitions))
	}
	for i, def := range definitions {
		if names[i] != def.Name {
			t.Fatalf("Names()[%d] = %q, want %q", i, names[i], def.Name)
		}
	}
}
