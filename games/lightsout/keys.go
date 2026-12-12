package lightsout

import (
	"charm.land/bubbles/v2/key"
	"github.com/FelineStateMachine/puzzletea/game"
)

type KeyMap struct {
	game.CursorKeyMap
	Toggle key.Binding
}

var DefaultKeyMap = KeyMap{
	CursorKeyMap: game.DefaultCursorKeyMap,

	Toggle: key.NewBinding(
		key.WithKeys("enter", "space"),
		key.WithHelp("enter/space", "Toggle"),
	),
}

func (m *Model) updateKeyBindings() {
	m.keys.LimitTo(m.cursor, m.width-1, m.height-1)
	m.keys.Toggle.SetEnabled(!m.IsSolved())
}
