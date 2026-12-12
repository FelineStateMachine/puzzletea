package app

import (
	"strings"
	"testing"

	"github.com/FelineStateMachine/puzzletea/puzzle"
	"github.com/FelineStateMachine/puzzletea/registry"
	"github.com/charmbracelet/x/ansi"
)

func TestHelpDetailViewportRendersMarkdown(t *testing.T) {
	entry := registry.Entry{
		Definition: puzzle.Definition{Name: "Nonogram"},
		Help:       "# Nonogram\n\n- a **bold** clue\n",
	}

	vp := helpDetailViewport(entry, 100, 30)
	got := ansi.Strip(vp.View())
	if !strings.Contains(got, "Nonogram") || !strings.Contains(got, "• a bold clue") {
		t.Fatalf("help viewport = %q", got)
	}
	if strings.Contains(got, "**") || strings.Contains(got, "# ") {
		t.Fatalf("help viewport kept Markdown markers: %q", got)
	}
}
