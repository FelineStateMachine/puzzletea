package sudokurgb

import "github.com/FelineStateMachine/puzzletea/games/sudoku"

type KeyMap = sudoku.KeyMap

var DefaultKeyMap = sudoku.NewKeyMap(valueCount)

func (m *Model) updateKeyBindings() {
	m.keys.LimitTo(m.cursor, gridSize-1, gridSize-1)

	allowInteraction := !m.IsProvidedCell()
	m.keys.FillValue.SetEnabled(allowInteraction)
	m.keys.ClearCell.SetEnabled(allowInteraction)
}

func (m Model) IsProvidedCell() bool {
	return m.providedGrid[m.cursor.Y][m.cursor.X]
}
