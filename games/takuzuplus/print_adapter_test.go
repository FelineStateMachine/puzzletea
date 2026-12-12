package takuzuplus

import (
	"testing"

	"github.com/FelineStateMachine/puzzletea/games/takuzu"
)

func TestBuildPrintableTakuzuPlusKeepsRelations(t *testing.T) {
	printable, err := BuildPrintable([]byte(`{"size":4,"state":"01..\n10..\n0011\n1111","provided":"#...\n.##.\n####\n#...","horizontal_relations":"=x.\n...\n..=\n...","vertical_relations":"x...\n.=..\n...x"}`))
	if err != nil {
		t.Fatal(err)
	}
	data, ok := printable.(*takuzu.PrintData)
	if !ok || data == nil {
		t.Fatalf("printable = %#v, want *takuzu.PrintData", printable)
	}
	for _, tc := range []struct {
		name string
		got  string
		want string
	}{
		{"horizontal[0][0]", data.HorizontalRelations[0][0], "="},
		{"horizontal[0][1]", data.HorizontalRelations[0][1], "x"},
		{"vertical[0][0]", data.VerticalRelations[0][0], "x"},
		{"vertical[1][1]", data.VerticalRelations[1][1], "="},
		{"given[1][1]", data.Givens[1][1], "0"},
	} {
		if tc.got != tc.want {
			t.Fatalf("%s = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
	if got, want := len(data.HorizontalRelations[0]), 3; got != want {
		t.Fatalf("horizontal row width = %d, want %d", got, want)
	}
	if got, want := len(data.VerticalRelations), 3; got != want {
		t.Fatalf("vertical rows = %d, want %d", got, want)
	}
}
