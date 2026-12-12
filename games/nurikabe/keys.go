package nurikabe

import (
	"charm.land/bubbles/v2/key"
	"github.com/FelineStateMachine/puzzletea/game"
)

type KeyMap struct {
	game.CursorKeyMap
	SetSea    key.Binding
	SetIsland key.Binding
	Clear     key.Binding
}

var DefaultKeyMap = KeyMap{
	CursorKeyMap: game.DefaultCursorKeyMap,
	SetSea: key.NewBinding(
		key.WithKeys("x"),
		key.WithHelp("x", "Sea"),
	),
	SetIsland: key.NewBinding(
		key.WithKeys("z"),
		key.WithHelp("z", "Island"),
	),
	Clear: key.NewBinding(
		key.WithKeys("backspace", "delete"),
		key.WithHelp("bkspc", "Clear"),
	),
}

func (m *Model) updateKeyBindings() {
	m.keys.LimitTo(m.cursor, m.width-1, m.height-1)

	locked := isClueCell(m.clues, m.cursor.X, m.cursor.Y) || m.solved
	m.keys.SetSea.SetEnabled(!locked)
	m.keys.SetIsland.SetEnabled(!locked)
	m.keys.Clear.SetEnabled(!locked)
}
