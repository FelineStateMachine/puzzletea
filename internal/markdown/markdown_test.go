package markdown

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FelineStateMachine/puzzletea/theme"
	"github.com/charmbracelet/x/ansi"
)

func plain(src string, width int) string {
	return ansi.Strip(Render(src, width, theme.Current()))
}

func TestRenderBlocks(t *testing.T) {
	src := "# Title\n\nSome **bold** and *soft* text with `code`.\n\n" +
		"- first item\n  continues here\n- second\n\n1. one\n2. two\n\n> quoted\n\n---\n\n" +
		"| Key | Action |\n| :--- | :--- |\n| `Ctrl+R` | Reset |\n"
	got := plain(src, 60)
	want := strings.Join([]string{
		"Title",
		"",
		"Some bold and soft text with code.",
		"",
		"• first item continues here",
		"• second",
		"",
		"1. one",
		"2. two",
		"",
		"│ quoted",
		"",
		strings.Repeat("─", 60),
		"",
	}, "\n")
	if !strings.HasPrefix(got, want) {
		t.Fatalf("got:\n%s\nwant prefix:\n%s", got, want)
	}
	for _, cell := range []string{"Key", "Action", "Ctrl+R", "Reset"} {
		if !strings.Contains(got, cell) {
			t.Errorf("table missing %q:\n%s", cell, got)
		}
	}
	if strings.Contains(got, ":---") {
		t.Errorf("table separator row rendered:\n%s", got)
	}
}

func TestRenderWrapsListItemsWithHangingIndent(t *testing.T) {
	got := plain("- alpha beta gamma delta epsilon", 14)
	want := "• alpha beta\n  gamma delta\n  epsilon"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRenderKeepsSnakeCaseAndLoneAsterisks(t *testing.T) {
	got := plain("use cell_size and 2 * 3 * 4", 80)
	if got != "use cell_size and 2 * 3 * 4" {
		t.Fatalf("got %q", got)
	}
}

func TestRenderFollowsTheme(t *testing.T) {
	t.Cleanup(func() { _ = theme.Apply("") })
	if err := theme.Apply(""); err != nil {
		t.Fatal(err)
	}
	before := Render("# Heading", 40, theme.Current())
	if err := theme.Apply("Dracula"); err != nil {
		t.Fatal(err)
	}
	after := Render("# Heading", 40, theme.Current())
	if before == after {
		t.Fatal("expected heading colors to change with the theme")
	}
}

// Every game help file must fit its width and leave no Markdown markers.
func TestRenderGameHelpFiles(t *testing.T) {
	files, err := filepath.Glob("../../games/*/help.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no help files found: %v", err)
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, width := range []int{30, 60, 100} {
			out := Render(string(src), width, theme.Current())
			for _, line := range strings.Split(out, "\n") {
				if w := ansi.StringWidth(line); w > width {
					t.Errorf("%s at width %d: line is %d wide: %q", f, width, w, ansi.Strip(line))
				}
				if s := ansi.Strip(line); strings.Contains(s, "**") || strings.Contains(s, "`") {
					t.Errorf("%s: unrendered marker in %q", f, s)
				}
			}
		}
	}
}
