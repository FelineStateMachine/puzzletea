package nurikabe

import (
	"github.com/FelineStateMachine/puzzletea/game"
)

func (m *Model) screenToGrid(screenX, screenY int) (col, row int, ok bool) {
	return m.screenToGridAt(screenX, screenY, false)
}

func (m *Model) screenToGridDrag(screenX, screenY int) (col, row int, ok bool) {
	return m.screenToGridAt(screenX, screenY, true)
}

func (m *Model) screenToGridAt(screenX, screenY int, includeSeparators bool) (col, row int, ok bool) {
	ox, oy := m.origin.Get(m.gridOrigin)
	return game.DynamicGridScreenToCell(
		game.DynamicGridMetrics{
			Width:     m.width,
			Height:    m.height,
			CellWidth: cellWidth,
		},
		ox,
		oy,
		screenX,
		screenY,
		includeSeparators,
	)
}

func (m *Model) gridOrigin() (x, y int) {
	title := game.TitleBarView("Nurikabe", m.modeTitle, m.solved)
	grid := gridView(*m)
	return game.DynamicGridOrigin(m.origin.Width(), m.origin.Height(), m.View(), title, grid)
}
