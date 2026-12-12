package shikaku

import (
	"charm.land/bubbles/v2/key"
	"github.com/FelineStateMachine/puzzletea/game"
)

type KeyMap struct {
	game.CursorKeyMap
	ShrinkUp    key.Binding
	ShrinkDown  key.Binding
	ShrinkLeft  key.Binding
	ShrinkRight key.Binding
	Select      key.Binding
	Delete      key.Binding
}

var DefaultKeyMap = KeyMap{
	CursorKeyMap: game.DefaultCursorKeyMap,
	ShrinkUp: key.NewBinding(
		key.WithKeys("shift+up", "K", "W"),
		key.WithHelp("shift+↑", "Shrink up"),
	),
	ShrinkDown: key.NewBinding(
		key.WithKeys("shift+down", "J", "S"),
		key.WithHelp("shift+↓", "Shrink down"),
	),
	ShrinkLeft: key.NewBinding(
		key.WithKeys("shift+left", "H", "A"),
		key.WithHelp("shift+←", "Shrink left"),
	),
	ShrinkRight: key.NewBinding(
		key.WithKeys("shift+right", "L", "D"),
		key.WithHelp("shift+→", "Shrink right"),
	),
	Select: key.NewBinding(
		key.WithKeys("enter", "space"),
		key.WithHelp("enter/space", "Select/Confirm"),
	),
	Delete: key.NewBinding(
		key.WithKeys("backspace", "delete"),
		key.WithHelp("bkspc", "Cancel/Delete"),
	),
}
