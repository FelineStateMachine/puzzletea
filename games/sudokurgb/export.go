package sudokurgb

import (
	"encoding/json"
	"fmt"

	"github.com/FelineStateMachine/puzzletea/games/sudoku"
)

// Save is the Sudoku board save: Sudoku RGB stores the same fields.
type Save = sudoku.Save

func ImportModel(data []byte) (*Model, error) {
	var save Save
	if err := json.Unmarshal(data, &save); err != nil {
		return nil, err
	}

	provided := make([]cell, len(save.Provided))
	for i, ec := range save.Provided {
		provided[i] = cell{x: ec.X, y: ec.Y, v: ec.V}
	}

	g := newGrid(provided)
	values := sudoku.DecodeValues(save.Grid, valueCount)
	for y := range gridSize {
		for x := range gridSize {
			if values[y][x] != 0 {
				g[y][x].v = values[y][x]
			}
		}
	}

	return &Model{
		grid:         g,
		provided:     provided,
		providedGrid: buildProvidedGrid(provided),
		analysis:     analyzeGrid(g),
		modeTitle:    save.ModeTitle,
		keys:         DefaultKeyMap,
	}, nil
}

func (m Model) GetSave() ([]byte, error) {
	provided := make([]sudoku.SaveCell, len(m.provided))
	for i, c := range m.provided {
		provided[i] = sudoku.SaveCell{X: c.x, Y: c.y, V: c.v}
	}
	var values [gridSize][gridSize]int
	for y := range gridSize {
		for x := range gridSize {
			values[y][x] = m.grid[y][x].v
		}
	}
	save := Save{
		Grid:      sudoku.EncodeValues(values),
		Provided:  provided,
		ModeTitle: m.modeTitle,
	}
	jsonData, err := json.Marshal(save)
	if err != nil {
		return nil, fmt.Errorf("unable to marshal save data: %w", err)
	}
	return jsonData, nil
}
