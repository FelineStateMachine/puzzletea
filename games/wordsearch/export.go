package wordsearch

import (
	"encoding/json"
	"fmt"

	"github.com/FelineStateMachine/puzzletea/game"
)

type Save struct {
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Grid       string `json:"grid"`
	Words      []Word `json:"words"`
	CursorX    int    `json:"cursor_x"`
	CursorY    int    `json:"cursor_y"`
	Selection  int    `json:"selection"`
	SelectionX int    `json:"selection_x"`
	SelectionY int    `json:"selection_y"`
	Solved     bool   `json:"solved"`
}

func ImportModel(data []byte) (*Model, error) {
	var exported Save
	if err := json.Unmarshal(data, &exported); err != nil {
		return nil, err
	}
	g := newGrid(state(exported.Grid))
	if err := validateSave(exported, g); err != nil {
		return nil, err
	}

	return &Model{
		width:          exported.Width,
		height:         exported.Height,
		grid:           g,
		words:          exported.Words,
		cursor:         game.Cursor{X: exported.CursorX, Y: exported.CursorY},
		selection:      selectionState(exported.Selection),
		selectionStart: game.Cursor{X: exported.SelectionX, Y: exported.SelectionY},
		keys:           DefaultKeyMap,
		solved:         exported.Solved,
		foundCells:     buildFoundCells(exported.Width, exported.Height, exported.Words),
	}, nil
}

func (m Model) GetSave() ([]byte, error) {
	data := Save{
		Width:      m.width,
		Height:     m.height,
		Grid:       m.grid.String(),
		Words:      m.words,
		CursorX:    m.cursor.X,
		CursorY:    m.cursor.Y,
		Selection:  int(m.selection),
		SelectionX: m.selectionStart.X,
		SelectionY: m.selectionStart.Y,
		Solved:     m.solved,
	}
	return json.Marshal(data)
}

func validateSave(s Save, g grid) error {
	if s.Width <= 0 || s.Height <= 0 {
		return fmt.Errorf("invalid word search board size %dx%d", s.Width, s.Height)
	}
	if len(g) != s.Height {
		return fmt.Errorf("word search grid has %d rows, want %d", len(g), s.Height)
	}
	for y, row := range g {
		if len(row) != s.Width {
			return fmt.Errorf("word search grid row %d has %d cells, want %d", y, len(row), s.Width)
		}
	}
	in := func(x, y int) bool { return x >= 0 && x < s.Width && y >= 0 && y < s.Height }
	for _, w := range s.Words {
		if !in(w.Start.X, w.Start.Y) || !in(w.End.X, w.End.Y) {
			return fmt.Errorf("word %q runs outside the %dx%d board", w.Text, s.Width, s.Height)
		}
	}
	if !in(s.CursorX, s.CursorY) || !in(s.SelectionX, s.SelectionY) {
		return fmt.Errorf("word search cursor is outside the %dx%d board", s.Width, s.Height)
	}
	return nil
}
