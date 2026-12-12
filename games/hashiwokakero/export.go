package hashiwokakero

import (
	"encoding/json"
	"fmt"
)

type Save struct {
	Width     int      `json:"width"`
	Height    int      `json:"height"`
	Islands   []Island `json:"islands"`
	Bridges   []Bridge `json:"bridges"`
	ModeTitle string   `json:"mode_title,omitempty"`
}

func ImportModel(data []byte) (*Model, error) {
	var save Save
	if err := json.Unmarshal(data, &save); err != nil {
		return nil, err
	}
	if err := validateSave(save); err != nil {
		return nil, err
	}

	cursorIsland := 0
	if len(save.Islands) > 0 {
		cursorIsland = save.Islands[0].ID
	}

	return &Model{
		puzzle: Puzzle{
			Width:   save.Width,
			Height:  save.Height,
			Islands: save.Islands,
			Bridges: save.Bridges,
		},
		cursorIsland: cursorIsland,
		modeTitle:    save.ModeTitle,
		keys:         DefaultKeyMap,
	}, nil
}

func (m Model) GetSave() ([]byte, error) {
	save := Save{
		Width:     m.puzzle.Width,
		Height:    m.puzzle.Height,
		Islands:   m.puzzle.Islands,
		Bridges:   m.puzzle.Bridges,
		ModeTitle: m.modeTitle,
	}
	jsonData, err := json.Marshal(save)
	if err != nil {
		return nil, fmt.Errorf("unable to marshal save data: %w", err)
	}
	return jsonData, nil
}

func validateSave(save Save) error {
	if save.Width <= 0 || save.Height <= 0 {
		return fmt.Errorf("invalid hashiwokakero board size %dx%d", save.Width, save.Height)
	}
	ids := make(map[int]bool, len(save.Islands))
	for _, isl := range save.Islands {
		if isl.X < 0 || isl.X >= save.Width || isl.Y < 0 || isl.Y >= save.Height {
			return fmt.Errorf("island %d at (%d, %d) is outside the %dx%d board", isl.ID, isl.X, isl.Y, save.Width, save.Height)
		}
		if ids[isl.ID] {
			return fmt.Errorf("duplicate island id %d", isl.ID)
		}
		ids[isl.ID] = true
	}
	for _, b := range save.Bridges {
		if !ids[b.Island1] || !ids[b.Island2] || b.Island1 == b.Island2 {
			return fmt.Errorf("bridge %d-%d does not join two islands", b.Island1, b.Island2)
		}
		if b.Count < 1 || b.Count > 2 {
			return fmt.Errorf("bridge %d-%d has count %d, want 1 or 2", b.Island1, b.Island2, b.Count)
		}
	}
	return nil
}
