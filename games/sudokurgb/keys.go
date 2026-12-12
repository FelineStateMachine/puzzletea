package sudokurgb

import "github.com/FelineStateMachine/puzzletea/games/sudoku"

type KeyMap = sudoku.KeyMap

var DefaultKeyMap = sudoku.NewKeyMap(valueCount)

func (m *Model) updateKeyBindings() {
	m.keys.Up.SetEnabled(m.cursor.Y > 0)
	m.keys.Down.SetEnabled(m.cursor.Y < gridSize-1)
	m.keys.Left.SetEnabled(m.cursor.X > 0)
	m.keys.Right.SetEnabled(m.cursor.X < gridSize-1)

	allowInteraction := !m.IsProvidedCell()
	m.keys.FillValue.SetEnabled(allowInteraction)
	m.keys.ClearCell.SetEnabled(allowInteraction)
}

func (m Model) IsProvidedCell() bool {
	return m.providedGrid[m.cursor.Y][m.cursor.X]
}
