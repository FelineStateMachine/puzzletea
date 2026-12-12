package sudoku

import "github.com/FelineStateMachine/puzzletea/game"

func (m *Model) screenToGrid(screenX, screenY int) (col, row int, ok bool) {
	ox, oy := m.origin.Get(m.gridOrigin)
	return game.DynamicGridScreenToCell(
		game.DynamicGridMetrics{Width: gridSize, Height: gridSize, CellWidth: cellWidth},
		ox,
		oy,
		screenX,
		screenY,
		false,
	)
}

func (m *Model) gridOrigin() (x, y int) {
	solved := m.isSolved()
	title := game.TitleBarView("Sudoku", m.modeTitle, solved)
	grid := renderGrid(*m, solved)
	return game.DynamicGridOrigin(m.origin.Width(), m.origin.Height(), m.View(), title, grid)
}
