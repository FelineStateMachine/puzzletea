package app

import (
	"strings"
	"testing"

	"github.com/FelineStateMachine/puzzletea/puzzle"
	"github.com/FelineStateMachine/puzzletea/registry"
	"github.com/charmbracelet/x/ansi"
)

func TestUpdateHelpDetailViewportRendersMarkdown(t *testing.T) {
	m := model{
		width:  100,
		height: 30,
		help: helpState{
			category: registry.Entry{
				Definition: puzzle.Definition{Name: "Nonogram"},
				Help:       "# Nonogram\n\n- a **bold** clue\n",
			},
		},
	}

	m = m.updateHelpDetailViewport()
	got := ansi.Strip(m.help.viewport.View())
	if !strings.Contains(got, "Nonogram") || !strings.Contains(got, "• a bold clue") {
		t.Fatalf("help viewport = %q", got)
	}
	if strings.Contains(got, "**") || strings.Contains(got, "# ") {
		t.Fatalf("help viewport kept Markdown markers: %q", got)
	}
}
