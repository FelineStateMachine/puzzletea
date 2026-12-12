package fillomino

import (
	"charm.land/bubbles/v2/key"
	"github.com/FelineStateMachine/puzzletea/game"
)

type KeyMap struct {
	game.CursorKeyMap
	Clear key.Binding
}

var DefaultKeyMap = KeyMap{
	CursorKeyMap: game.DefaultCursorKeyMap,
	Clear: key.NewBinding(
		key.WithKeys("backspace", "delete"),
		key.WithHelp("bkspc", "Clear"),
	),
}

func (m *Model) updateKeyBindings() {
	m.keys.LimitTo(m.cursor, m.width-1, m.height-1)

	locked := m.provided[m.cursor.Y][m.cursor.X]
	enabled := !locked && !m.solved
	m.keys.Clear.SetEnabled(enabled)
}
