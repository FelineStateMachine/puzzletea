package shikaku

import (
	"encoding/json"
	"fmt"

	"github.com/FelineStateMachine/puzzletea/game"
)

// Save represents the serialized state of a Shikaku game.
type Save struct {
	Width      int         `json:"width"`
	Height     int         `json:"height"`
	Clues      []Clue      `json:"clues"`
	Rectangles []Rectangle `json:"rectangles"`
	ModeTitle  string      `json:"mode_title"`
}

func (m Model) GetSave() ([]byte, error) {
	save := Save{
		Width:      m.puzzle.Width,
		Height:     m.puzzle.Height,
		Clues:      m.puzzle.Clues,
		Rectangles: m.puzzle.Rectangles,
		ModeTitle:  m.modeTitle,
	}
	data, err := json.Marshal(save)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal shikaku save: %w", err)
	}
	return data, nil
}

// ImportModel reconstructs a Model from saved JSON data.
func ImportModel(data []byte) (*Model, error) {
	var s Save
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("failed to unmarshal shikaku save: %w", err)
	}
	if err := validateSave(s); err != nil {
		return nil, err
	}

	p := Puzzle{
		Width:      s.Width,
		Height:     s.Height,
		Clues:      s.Clues,
		Rectangles: s.Rectangles,
	}

	return &Model{
		puzzle:    p,
		cursor:    game.Cursor{X: 0, Y: 0},
		keys:      DefaultKeyMap,
		modeTitle: s.ModeTitle,
	}, nil
}

func validateSave(s Save) error {
	if s.Width <= 0 || s.Height <= 0 {
		return fmt.Errorf("invalid shikaku board size %dx%d", s.Width, s.Height)
	}
	for _, c := range s.Clues {
		if c.X < 0 || c.X >= s.Width || c.Y < 0 || c.Y >= s.Height {
			return fmt.Errorf("clue %d at (%d, %d) is outside the %dx%d board", c.ID, c.X, c.Y, s.Width, s.Height)
		}
	}
	for _, r := range s.Rectangles {
		if r.W <= 0 || r.H <= 0 || r.X < 0 || r.Y < 0 || r.X+r.W > s.Width || r.Y+r.H > s.Height {
			return fmt.Errorf("rectangle %dx%d at (%d, %d) is outside the %dx%d board", r.W, r.H, r.X, r.Y, s.Width, s.Height)
		}
	}
	return nil
}
