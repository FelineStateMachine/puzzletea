package takuzu

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/FelineStateMachine/puzzletea/game"
)

// Save represents the serialized state of a Takuzu or Takuzu+ game. Only
// Takuzu+ saves carry relation clues.
type Save struct {
	Size                int    `json:"size"`
	State               string `json:"state"`
	Provided            string `json:"provided"`
	ModeTitle           string `json:"mode_title"`
	HorizontalRelations string `json:"horizontal_relations,omitempty"`
	VerticalRelations   string `json:"vertical_relations,omitempty"`
}

func (m Model) GetSave() ([]byte, error) {
	save := Save{
		Size:      m.size,
		State:     m.grid.String(),
		Provided:  game.EncodeMask(m.provided),
		ModeTitle: m.modeTitle,
	}
	if m.relations.present() {
		save.HorizontalRelations = encodeRelationRows(m.relations.Horizontal)
		save.VerticalRelations = encodeRelationRows(m.relations.Vertical)
	}
	data, err := json.Marshal(save)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal %s save: %w", strings.ToLower(m.name()), err)
	}
	return data, nil
}

// ImportModel reconstructs a Takuzu Model from saved JSON data.
func ImportModel(data []byte) (*Model, error) {
	return importModel(data, false)
}

// ImportPlusModel reconstructs a Takuzu+ Model from saved JSON data.
func ImportPlusModel(data []byte) (*Model, error) {
	return importModel(data, true)
}

func importModel(data []byte, withRelations bool) (*Model, error) {
	name := "takuzu"
	if withRelations {
		name = "takuzu+"
	}
	var s Save
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("failed to unmarshal %s save: %w", name, err)
	}
	if s.Size <= 0 {
		return nil, fmt.Errorf("invalid grid size in save: %d", s.Size)
	}

	g := newGrid(state(s.State))
	provided := game.DecodeMask(s.Provided, s.Size, s.Size)

	initial := g.clone()
	for y := range s.Size {
		for x := range s.Size {
			if !provided[y][x] {
				initial[y][x] = emptyCell
			}
		}
	}

	m := &Model{
		size:        s.Size,
		grid:        g,
		initialGrid: initial,
		provided:    provided,
		cursor:      game.Cursor{X: 0, Y: 0},
		keys:        DefaultKeyMap,
		modeTitle:   s.ModeTitle,
	}
	if withRelations {
		m.relations = Relations{
			Horizontal: decodeRelationRows(s.HorizontalRelations, s.Size, max(s.Size-1, 0)),
			Vertical:   decodeRelationRows(s.VerticalRelations, max(s.Size-1, 0), s.Size),
		}
	}
	m.solved = m.checkSolved()
	return m, nil
}
