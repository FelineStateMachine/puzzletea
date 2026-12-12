package sudoku

import (
	"encoding/json"
	"fmt"
	"strings"
)

// SaveCell is one given in a saved 9x9 board.
type SaveCell struct {
	X int `json:"x"`
	Y int `json:"y"`
	V int `json:"v"`
}

// Save is the saved form of a Sudoku or Sudoku RGB board: the current
// digits, one row per line, and the givens.
type Save struct {
	Grid      string     `json:"grid"`
	Provided  []SaveCell `json:"provided"`
	ModeTitle string     `json:"mode_title,omitempty"`
}

// EncodeValues writes a 9x9 board as nine lines of digits, 0 for empty.
func EncodeValues(values [gridSize][gridSize]int) string {
	var b strings.Builder
	for y := range gridSize {
		for x := range gridSize {
			b.WriteByte(byte('0' + values[y][x]))
		}
		if y < gridSize-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// DecodeValues reads a board written by EncodeValues, dropping any value
// outside 1..maxValue.
func DecodeValues(encoded string, maxValue int) [gridSize][gridSize]int {
	var values [gridSize][gridSize]int
	rows := strings.Split(encoded, "\n")
	for y := 0; y < gridSize && y < len(rows); y++ {
		for x := 0; x < gridSize && x < len(rows[y]); x++ {
			if v := int(rows[y][x] - '0'); v >= 1 && v <= maxValue {
				values[y][x] = v
			}
		}
	}
	return values
}

func gridToString(g grid) string {
	var values [gridSize][gridSize]int
	for y := range gridSize {
		for x := range gridSize {
			values[y][x] = g[y][x].v
		}
	}
	return EncodeValues(values)
}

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
	values := DecodeValues(save.Grid, 9)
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
		conflicts:    computeConflicts(g),
		modeTitle:    save.ModeTitle,
		keys:         DefaultKeyMap,
	}, nil
}

func (m Model) GetSave() ([]byte, error) {
	provided := make([]SaveCell, len(m.provided))
	for i, c := range m.provided {
		provided[i] = SaveCell{X: c.x, Y: c.y, V: c.v}
	}
	save := Save{
		Grid:      gridToString(m.grid),
		Provided:  provided,
		ModeTitle: m.modeTitle,
	}
	jsonData, err := json.Marshal(save)
	if err != nil {
		return nil, fmt.Errorf("unable to marshal save data: %w", err)
	}
	return jsonData, nil
}
