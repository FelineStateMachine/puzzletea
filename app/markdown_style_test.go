package app

import (
	"testing"

	"github.com/FelineStateMachine/puzzletea/puzzle"
	"github.com/FelineStateMachine/puzzletea/registry"
	"github.com/FelineStateMachine/puzzletea/theme"
)

func TestUpdateHelpDetailViewportRebuildsRendererAfterThemeChange(t *testing.T) {
	if err := theme.Apply(""); err != nil {
		t.Fatalf("apply default theme: %v", err)
	}
	t.Cleanup(func() { _ = theme.Apply("") })

	m := model{
		width:  100,
		height: 30,
		help: helpState{
			category: registry.Entry{
				Definition: puzzle.Definition{Name: "Nonogram"},
				Help:       "# Nonogram\n\n- clue\n",
			},
		},
	}

	m = m.updateHelpDetailViewport()
	if m.help.renderer == nil {
		t.Fatal("expected initial help renderer")
	}

	initialRenderer := m.help.renderer
	initialThemeKey := m.help.rendererTheme

	m = m.updateHelpDetailViewport()
	if m.help.renderer != initialRenderer {
		t.Fatal("expected help renderer to be reused when width and theme are unchanged")
	}

	if err := theme.Apply("Dracula"); err != nil {
		t.Fatalf("apply Dracula theme: %v", err)
	}

	m = m.updateHelpDetailViewport()
	if m.help.renderer == nil {
		t.Fatal("expected help renderer after theme change")
	}
	if m.help.renderer == initialRenderer {
		t.Fatal("expected help renderer to rebuild after theme change")
	}
	if m.help.rendererTheme == initialThemeKey {
		t.Fatalf("renderer theme key = %q, want change from %q", m.help.rendererTheme, initialThemeKey)
	}
}
