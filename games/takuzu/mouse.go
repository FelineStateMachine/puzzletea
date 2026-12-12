package takuzu

import "github.com/FelineStateMachine/puzzletea/game"

func (m *Model) screenToGrid(screenX, screenY int) (col, row int, ok bool) {
	ox, oy := m.origin.Get(m.gridOrigin)
	return game.DynamicGridScreenToCell(
		game.DynamicGridMetrics{
			Width:     m.size,
			Height:    m.size,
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
	title := game.TitleBarView("Takuzu", m.modeTitle, m.solved)
	grid := gridView(*m)
	return game.DynamicGridOrigin(m.origin.Width(), m.origin.Height(), m.View(), title, grid)
}
