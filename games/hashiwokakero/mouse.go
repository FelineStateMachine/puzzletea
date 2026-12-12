package hashiwokakero

import "github.com/FelineStateMachine/puzzletea/game"

func (m *Model) screenToGrid(screenX, screenY int) (col, row int, ok bool) {
	ox, oy := m.origin.Get(m.gridOrigin)
	return game.DynamicGridScreenToCell(
		game.DynamicGridMetrics{
			Width:     m.puzzle.Width,
			Height:    m.puzzle.Height,
			CellWidth: cellWidth,
		},
		ox,
		oy,
		screenX,
		screenY,
		false,
	)
}

func (m *Model) gridOrigin() (x, y int) {
	solved := m.puzzle.IsSolved()
	title := game.TitleBarView("Hashiwokakero", m.modeTitle, solved)
	grid := gridView(m, solved)
	return game.DynamicGridOrigin(m.origin.Width(), m.origin.Height(), m.View(), title, grid)
}
