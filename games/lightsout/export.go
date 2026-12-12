package lightsout

import (
	"encoding/json"
	"fmt"

	"github.com/FelineStateMachine/puzzletea/game"
)

type Save struct {
	Grid        [][]bool `json:"grid"`
	InitialGrid [][]bool `json:"initial_grid,omitempty"`
	CursorX     int      `json:"cx"`
	CursorY     int      `json:"cy"`
	ModeTitle   string   `json:"mode_title"`
}

func (m Model) GetSave() ([]byte, error) {
	save := Save{
		Grid:        m.grid,
		InitialGrid: m.initialGrid,
		CursorX:     m.cursor.X,
		CursorY:     m.cursor.Y,
		ModeTitle:   m.modeTitle,
	}
	jsonData, err := json.Marshal(save)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal lightsout save: %w", err)
	}
	return jsonData, nil
}

func ImportModel(data []byte) (*Model, error) {
	var s Save
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("failed to unmarshal lightsout save: %w", err)
	}

	if len(s.Grid) == 0 {
		return nil, fmt.Errorf("empty grid in save")
	}

	h := len(s.Grid)
	w := len(s.Grid[0])
	if w == 0 {
		return nil, fmt.Errorf("empty grid row in save")
	}
	for y, row := range s.Grid {
		if len(row) != w {
			return nil, fmt.Errorf("lightsout grid row %d has %d cells, want %d", y, len(row), w)
		}
	}
	if s.CursorX < 0 || s.CursorX >= w || s.CursorY < 0 || s.CursorY >= h {
		return nil, fmt.Errorf("lightsout cursor (%d, %d) is outside the %dx%d board", s.CursorX, s.CursorY, w, h)
	}

	initial := s.InitialGrid
	if len(initial) == 0 {
		initial = make([][]bool, h)
		for y := range h {
			initial[y] = make([]bool, w)
			copy(initial[y], s.Grid[y])
		}
	}
	if len(initial) != h {
		return nil, fmt.Errorf("lightsout initial grid has %d rows, want %d", len(initial), h)
	}
	for y, row := range initial {
		if len(row) != w {
			return nil, fmt.Errorf("lightsout initial grid row %d has %d cells, want %d", y, len(row), w)
		}
	}

	return &Model{
		grid:        s.Grid,
		initialGrid: initial,
		width:       w,
		height:      h,
		cursor:      game.Cursor{X: s.CursorX, Y: s.CursorY},
		modeTitle:   s.ModeTitle,
		keys:        DefaultKeyMap,
	}, nil
}
