package app

import (
	"testing"

	"github.com/FelineStateMachine/puzzletea/config"
)

func TestCreateStateStartsCollapsedAndRestoresCheckedLeaves(t *testing.T) {
	const leafID = "nonogram/nonogram"
	state := newCreateState(config.CreateConfig{
		SelectedLeafIDs: []string{leafID},
		Elo:             intPtr(1500),
	}, 80)

	if !state.checked[leafID] {
		t.Fatalf("expected %q to be checked", leafID)
	}
	if got := state.eloInput.Value(); got != "1500" {
		t.Fatalf("elo input = %q, want 1500", got)
	}
	for _, item := range state.visibleNodes() {
		if item.node.leaf != nil && item.node.leaf.id == leafID {
			return
		}
	}
	t.Fatalf("visible nodes = %#v, want restored top-level leaf %q", state.visibleNodes(), leafID)
}

func TestCreateStateIgnoresUnknownRestoredLeafIDs(t *testing.T) {
	const validLeafID = "nonogram/nonogram"
	state := newCreateState(config.CreateConfig{
		SelectedLeafIDs: []string{
			"nonogram/5x5",
			validLeafID,
			"stale/game/mode",
		},
	}, 80)

	if got := state.selectedCount(); got != 1 {
		t.Fatalf("selected count = %d, want 1", got)
	}
	if got := state.selectedLeafIDs(); len(got) != 1 || got[0] != validLeafID {
		t.Fatalf("selected leaf IDs = %#v, want [%q]", got, validLeafID)
	}
	if len(state.checked) != 1 || !state.checked[validLeafID] {
		t.Fatalf("checked map = %#v, want only %q", state.checked, validLeafID)
	}
}

func TestCreateStateDefaultStartsCollapsed(t *testing.T) {
	state := newCreateState(config.CreateConfig{}, 80)

	if len(state.visibleNodes()) != len(state.tree) {
		t.Fatalf("visible node count = %d, want %d", len(state.visibleNodes()), len(state.tree))
	}
}

func TestCreateStateDescendantLeafCountsIncludeCollapsedDescendants(t *testing.T) {
	state := newCreateState(config.CreateConfig{}, 80)
	nonogram := requireCreateNode(t, state.tree, "Nonogram")
	state.checked[nonogram.leaf.id] = true

	selected, total := state.descendantLeafCounts(nonogram)
	if selected != 1 || total != 1 {
		t.Fatalf("descendant counts = %d/%d, want 1/1", selected, total)
	}
}

func TestCreateStateToggleDescendantLeavesSelectsAllWhenAnyUnchecked(t *testing.T) {
	state := newCreateState(config.CreateConfig{}, 80)
	sudoku := requireCreateNode(t, state.tree, "Sudoku")
	state.checked[firstDescendantLeafID(t, sudoku.children[0])] = true

	state.toggleDescendantLeaves(sudoku)

	selected, total := state.descendantLeafCounts(sudoku)
	if selected != total || total == 0 {
		t.Fatalf("descendant counts after select-all = %d/%d, want all selected", selected, total)
	}
}

func requireCreateNode(t *testing.T, nodes []createTreeNode, title string) createTreeNode {
	t.Helper()
	for _, node := range nodes {
		if node.title == title {
			return node
		}
	}
	t.Fatalf("missing create node %q in %#v", title, childTitles(createTreeNode{children: nodes}))
	return createTreeNode{}
}

func childTitles(node createTreeNode) []string {
	titles := make([]string, 0, len(node.children))
	for _, child := range node.children {
		titles = append(titles, child.title)
	}
	return titles
}

func firstDescendantLeafID(t *testing.T, node createTreeNode) string {
	t.Helper()
	if node.leaf != nil {
		return node.leaf.id
	}
	for _, child := range node.children {
		if id := firstDescendantLeafID(t, child); id != "" {
			return id
		}
	}
	t.Fatalf("node %q has no descendant leaf", node.title)
	return ""
}

func intPtr(v int) *int { return &v }

func TestCreateStateEloDefaultsOnlyWhenUnset(t *testing.T) {
	for _, tc := range []struct {
		name string
		elo  *int
		want string
	}{
		{"unset", nil, "1200"},
		{"saved zero", intPtr(0), "0"},
		{"invalid", intPtr(-5), "1200"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := newCreateState(config.CreateConfig{Elo: tc.elo}, 80)
			if got := state.eloInput.Value(); got != tc.want {
				t.Fatalf("elo input = %q, want %s", got, tc.want)
			}
		})
	}
}
