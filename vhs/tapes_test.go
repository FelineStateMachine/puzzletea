// Package vhs holds the VHS tapes that record the README GIFs. The tests here
// replay each game tape's key presses against the same seeded puzzle the tape
// launches, so a generator or keymap change that would silently turn a demo
// into a no-op fails `go test` instead of shipping a broken GIF.
package vhs

import (
	"bufio"
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/games/lightsout"
	"github.com/FelineStateMachine/puzzletea/registry"
	"github.com/FelineStateMachine/puzzletea/resolve"
)

// launchRE matches the command a tape types to start a seeded game.
var launchRE = regexp.MustCompile(`new\s+("[^"]+"|\S+)\s+--difficulty\s+(\d+)\s+--with-seed\s+("[^"]+"|\S+)`)

type tape struct {
	game string
	elo  difficulty.Elo
	seed string
	keys []tea.KeyPressMsg
}

// parseTape reads the seeded launch line and every in-game key press after
// it, stopping at the first key that leaves the board (Escape or Ctrl+H).
func parseTape(t *testing.T, path string) tape {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var tp tape
	launched := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cmd, arg, _ := strings.Cut(line, " ")
		cmd, _, _ = strings.Cut(cmd, "@") // Right@100ms 8 is still Right
		if !launched {
			if cmd != "Type" {
				continue
			}
			m := launchRE.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			elo, _ := strconv.Atoi(m[2])
			tp.game, tp.elo, tp.seed = strings.Trim(m[1], `"'`), difficulty.Elo(elo), strings.Trim(m[3], `"'`)
			launched = true
			// The Enter that runs the command is not a game key.
			for sc.Scan() && strings.TrimSpace(sc.Text()) != "Enter" {
			}
			continue
		}

		var code rune
		switch cmd {
		case "Up":
			code = tea.KeyUp
		case "Down":
			code = tea.KeyDown
		case "Left":
			code = tea.KeyLeft
		case "Right":
			code = tea.KeyRight
		case "Enter":
			code = tea.KeyEnter
		case "Space":
			code = tea.KeySpace
		case "Backspace":
			code = tea.KeyBackspace
		case "Type":
			text := strings.Trim(arg, `"'`)
			for _, r := range text {
				tp.keys = append(tp.keys, tea.KeyPressMsg{Code: r, Text: string(r)})
			}
			continue
		case "Escape", "Ctrl+H":
			return tp
		default:
			continue
		}
		n := 1
		if arg != "" {
			if v, err := strconv.Atoi(strings.Fields(arg)[0]); err == nil {
				n = v
			}
		}
		for range n {
			tp.keys = append(tp.keys, tea.KeyPressMsg{Code: code})
		}
	}
	if !launched {
		t.Fatalf("%s: no seeded `new <game> --difficulty N --with-seed S` launch", path)
	}
	return tp
}

// replay spawns the tape's puzzle and feeds it the tape's key presses. It
// returns the starting save (games mutate their boards in place, so a copy
// of the model would not keep the start) and the final board.
func replay(t *testing.T, path string) (start []byte, after game.Gamer) {
	t.Helper()
	tp := parseTape(t, path)
	entry, ok := registry.Resolve(tp.game)
	if !ok {
		t.Fatalf("%s: unknown game %q", path, tp.game)
	}
	variant, err := resolve.VariantEntry(entry, "")
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := variant.Elo.SpawnElo(tp.seed, tp.elo)
	if err != nil {
		t.Fatalf("%s: spawn: %v", path, err)
	}
	g, _ = g.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	start, err = g.GetSave()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range tp.keys {
		g, _ = g.Update(k)
	}
	return start, g
}

func saveField[T any](t *testing.T, g game.Gamer, field string) T {
	t.Helper()
	data, err := g.GetSave()
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	var v T
	if err := json.Unmarshal(raw[field], &v); err != nil {
		t.Fatalf("save field %q: %v", field, err)
	}
	return v
}

// TestStatsTapeSolvesLightsOut guards the first-win demo: its presses must
// switch every light off, or Stats records no victory. On failure it prints
// the presses that solve the board the seed now produces.
func TestStatsTapeSolvesLightsOut(t *testing.T) {
	start, after := replay(t, "stats.tape")
	if after.IsSolved() {
		return
	}
	var save struct{ Grid [][]bool }
	if err := json.Unmarshal(start, &save); err != nil {
		t.Fatal(err)
	}
	t.Fatalf("stats.tape no longer solves its Lights Out board. Press these (x,y) cells instead, cursor starting at the center: %v",
		solveLightsOut(save.Grid))
}

// solveLightsOut finds a fewest-press solution by trying every set of
// top-row presses and chasing the remaining lights down the board.
func solveLightsOut(grid [][]bool) [][2]int {
	h, w := len(grid), len(grid[0])
	var best [][2]int
	for mask := 0; mask < 1<<w; mask++ {
		g := make([][]bool, h)
		for y := range grid {
			g[y] = append([]bool(nil), grid[y]...)
		}
		var presses [][2]int
		press := func(x, y int) {
			lightsout.Toggle(g, x, y)
			presses = append(presses, [2]int{x, y})
		}
		for x := range w {
			if mask&(1<<x) != 0 {
				press(x, 0)
			}
		}
		for y := 1; y < h; y++ {
			for x := range w {
				if g[y-1][x] {
					press(x, y)
				}
			}
		}
		if lightsout.IsSolved(g) && (best == nil || len(presses) < len(best)) {
			best = presses
		}
	}
	return best
}

// TestHashiTapeSolvesPuzzle guards the Hashiwokakero demo: it must lay every
// bridge and end on a solved board.
func TestHashiTapeSolvesPuzzle(t *testing.T) {
	_, after := replay(t, "hashiwokakero.tape")
	if !after.IsSolved() {
		data, _ := after.GetSave()
		t.Fatalf("hashiwokakero.tape no longer solves its board; final save: %s", data)
	}
}

// TestWordSearchTapeFindsWords guards the Word Search demo: every selection
// it confirms must find a word.
func TestWordSearchTapeFindsWords(t *testing.T) {
	_, after := replay(t, "wordsearch.tape")
	type word struct {
		Text  string
		Found bool
	}
	var found []string
	for _, w := range saveField[[]word](t, after, "words") {
		if w.Found {
			found = append(found, w.Text)
		}
	}
	if len(found) < 4 {
		t.Fatalf("wordsearch.tape should find 4 words, found %v", found)
	}
}
