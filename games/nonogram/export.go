package nonogram

import (
	"encoding/json"
	"fmt"
)

type Save struct {
	State     string               `json:"state"`
	Width     int                  `json:"width"`
	Height    int                  `json:"height"`
	RowHints  TomographyDefinition `json:"row-hints"`
	ColHints  TomographyDefinition `json:"col-hints"`
	ModeTitle string               `json:"mode_title,omitempty"`
}

func (m Model) GetSave() ([]byte, error) {
	save := Save{
		RowHints:  m.rowHints,
		ColHints:  m.colHints,
		State:     m.grid.String(),
		Width:     m.width,
		Height:    m.height,
		ModeTitle: m.modeTitle,
	}
	jsonData, err := json.Marshal(save)
	if err != nil {
		return nil, fmt.Errorf("unable to marshal save data: %w", err)
	}
	return jsonData, nil
}

func ImportModel(data []byte) (*Model, error) {
	var save Save
	if err := json.Unmarshal(data, &save); err != nil {
		return nil, err
	}
	g := newGrid(state(save.State))
	if err := validateSave(save, g); err != nil {
		return nil, err
	}
	curr := generateTomography(g)
	return &Model{
		width:        save.Width,
		height:       save.Height,
		rowHints:     save.RowHints,
		colHints:     save.ColHints,
		grid:         g,
		keys:         DefaultKeyMap,
		modeTitle:    save.ModeTitle,
		currentHints: curr,
		solved:       curr.rows.equal(save.RowHints) && curr.cols.equal(save.ColHints),
	}, nil
}

func validateSave(save Save, g grid) error {
	if save.Width <= 0 || save.Height <= 0 {
		return fmt.Errorf("invalid nonogram board size %dx%d", save.Width, save.Height)
	}
	if len(save.RowHints) != save.Height || len(save.ColHints) != save.Width {
		return fmt.Errorf("nonogram hints are %d rows by %d columns, want %d by %d",
			len(save.RowHints), len(save.ColHints), save.Height, save.Width)
	}
	if len(g) != save.Height {
		return fmt.Errorf("nonogram state has %d rows, want %d", len(g), save.Height)
	}
	for y, row := range g {
		if len(row) != save.Width {
			return fmt.Errorf("nonogram state row %d has %d cells, want %d", y, len(row), save.Width)
		}
	}
	return nil
}
