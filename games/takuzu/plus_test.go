package takuzu

import (
	"encoding/json"
	"image/color"
	"strings"
	"testing"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/theme"
	"github.com/charmbracelet/x/ansi"
)

func makeGrid4(rows ...string) grid {
	g := make(grid, len(rows))
	for i, row := range rows {
		g[i] = []rune(row)
	}
	return g
}

func testPlusModel() Model {
	m := testMouseModel4()
	m.relations = NewRelations(4)
	return m
}

func testMouseModel4() Model {
	puzzle := makeGrid4("0..1", "....", "....", "1..0")
	return Model{
		size:        4,
		grid:        puzzle,
		initialGrid: puzzle.clone(),
		provided: [][]bool{
			{true, false, false, true},
			{false, false, false, false},
			{false, false, false, false},
			{true, false, false, true},
		},
		keys:      DefaultKeyMap,
		modeTitle: "Test",
		origin:    game.NewGridOrigin(120, 40),
	}
}

func TestPlusSaveLoadRoundTrip(t *testing.T) {
	m := testPlusModel()
	m.relations.Horizontal[0][0] = RelationSame
	m.relations.Vertical[1][2] = RelationDiff

	data, err := m.GetSave()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := ImportPlusModel(data)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.relations.Horizontal[0][0] != RelationSame {
		t.Fatal("horizontal relation not preserved")
	}
	if loaded.relations.Vertical[1][2] != RelationDiff {
		t.Fatal("vertical relation not preserved")
	}
	if loaded.provided[0][1] {
		t.Fatal("provided mask should preserve editable cell")
	}
	if got := loaded.name(); got != "Takuzu+" {
		t.Fatalf("name = %q, want Takuzu+", got)
	}
}

func TestPlainSaveHasNoRelationFields(t *testing.T) {
	data, err := testMouseModel4().GetSave()
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"horizontal_relations", "vertical_relations"} {
		if _, ok := fields[key]; ok {
			t.Fatalf("plain Takuzu save has %q: %s", key, data)
		}
	}
}

func TestPlusImportWithoutRelationsKeepsTakuzuPlus(t *testing.T) {
	loaded, err := ImportPlusModel([]byte(`{"size":4,"state":"0..1\n....\n....\n1..0","provided":"#..#\n....\n....\n#..#"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.relations.Count(); got != 0 {
		t.Fatalf("relation count = %d, want 0", got)
	}
	if got := loaded.name(); got != "Takuzu+" {
		t.Fatalf("name = %q, want Takuzu+", got)
	}
}

func TestPlusSolvedNeedsRelations(t *testing.T) {
	solved := makeGrid4("0011", "1100", "1010", "0101")
	rels := NewRelations(4)
	rels.Horizontal[0][0] = RelationSame
	g, err := NewPlus(4, solved, [][]bool{
		{true, true, true, true},
		{true, true, true, true},
		{true, true, true, true},
		{true, true, true, true},
	}, rels)
	if err != nil {
		t.Fatal(err)
	}
	if !g.IsSolved() {
		t.Fatal("expected a grid that meets every clue to be solved")
	}

	rels.Horizontal[0][0] = RelationDiff
	g, err = NewPlus(4, solved, [][]bool{
		{true, true, true, true},
		{true, true, true, true},
		{true, true, true, true},
		{true, true, true, true},
	}, rels)
	if err != nil {
		t.Fatal(err)
	}
	if g.IsSolved() {
		t.Fatal("expected a grid that breaks a clue not to be solved")
	}
}

func TestGridViewRendersRelationClues(t *testing.T) {
	m := testPlusModel()
	m.grid = makeGrid4("0011", "1100", "1010", "0101")
	m.relations.Horizontal[0][0] = RelationDiff
	m.relations.Vertical[0][1] = RelationSame

	view := ansi.Strip(gridView(m))
	if !strings.Contains(view, "x") {
		t.Fatal("expected vertical relation clue in view")
	}
	if !strings.Contains(view, "=") {
		t.Fatal("expected horizontal relation clue in view")
	}
}

func relationBackground(m Model, bridge game.DynamicGridBridge) color.Color {
	return relationStateBackground(relationBridgeState(m, bridge))
}

func TestRelationBridgeBackgroundSatisfied(t *testing.T) {
	m := testPlusModel()
	m.grid[1][1] = zeroCell
	m.grid[1][2] = zeroCell
	m.relations.Horizontal[1][1] = RelationSame

	got := relationBackground(m, game.DynamicGridBridge{Kind: game.DynamicGridBridgeVertical, X: 2, Y: 1, Count: 2})
	if !sameColor(got, theme.Current().SuccessBG) {
		t.Fatal("expected satisfied relation clue to use success background")
	}
}

func TestRelationBridgeBackgroundConflict(t *testing.T) {
	m := testPlusModel()
	m.grid[0][0] = zeroCell
	m.grid[1][0] = zeroCell
	m.relations.Vertical[0][0] = RelationDiff

	got := relationBackground(m, game.DynamicGridBridge{Kind: game.DynamicGridBridgeHorizontal, X: 0, Y: 1, Count: 2})
	if !sameColor(got, game.ConflictBG()) {
		t.Fatal("expected conflicting relation clue to use conflict background")
	}
}

func TestRelationBridgeBackgroundIncompleteIsNeutral(t *testing.T) {
	m := testPlusModel()
	m.grid[1][1] = emptyCell
	m.grid[1][2] = oneCell
	m.relations.Horizontal[1][1] = RelationDiff

	got := relationBackground(m, game.DynamicGridBridge{Kind: game.DynamicGridBridgeVertical, X: 2, Y: 1, Count: 2})
	if got != nil {
		t.Fatal("expected incomplete relation clue to stay neutral")
	}
}

func TestPlainTakuzuHasNoRelationBackground(t *testing.T) {
	m := testMouseModel4()
	got := relationBackground(m, game.DynamicGridBridge{Kind: game.DynamicGridBridgeVertical, X: 2, Y: 1, Count: 2})
	if got != nil {
		t.Fatal("expected plain Takuzu bridges to stay neutral")
	}
}

func sameColor(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == b
	}
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}
