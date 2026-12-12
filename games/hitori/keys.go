package hitori

import (
	"github.com/FelineStateMachine/puzzletea/game"

	"charm.land/bubbles/v2/key"
)

type KeyMap struct {
	game.CursorKeyMap
	ShadeCell  key.Binding
	CircleCell key.Binding
	ClearCell  key.Binding
}

var DefaultKeyMap = KeyMap{
	CursorKeyMap: game.DefaultCursorKeyMap,
	ShadeCell: key.NewBinding(
		key.WithKeys("x"),
		key.WithHelp("x", "Shade"),
	),
	CircleCell: key.NewBinding(
		key.WithKeys("z"),
		key.WithHelp("z", "Circle"),
	),
	ClearCell: key.NewBinding(
		key.WithKeys("backspace", "delete"),
		key.WithHelp("bkspc", "Clear"),
	),
}

func (m *Model) updateKeyBindings() {
	m.keys.LimitTo(m.cursor, m.size-1, m.size-1)

	solved := m.solved
	m.keys.ShadeCell.SetEnabled(!solved)
	m.keys.CircleCell.SetEnabled(!solved)
	m.keys.ClearCell.SetEnabled(!solved)
}
