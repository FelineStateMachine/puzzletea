package spellpuzzle

import (
	"charm.land/bubbles/v2/key"
)

type KeyMap struct {
	Left    key.Binding
	Right   key.Binding
	Shuffle key.Binding
	Submit  key.Binding
	Back    key.Binding
}

var DefaultKeyMap = KeyMap{
	Left: key.NewBinding(
		key.WithKeys("left"),
		key.WithHelp("left", "Prev letter"),
	),
	Right: key.NewBinding(
		key.WithKeys("right"),
		key.WithHelp("right", "Next letter"),
	),
	Shuffle: key.NewBinding(
		key.WithKeys("1"),
		key.WithHelp("1", "Shuffle letters"),
	),
	Submit: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "Submit word"),
	),
	Back: key.NewBinding(
		key.WithKeys("backspace", "delete"),
		key.WithHelp("bkspc", "Delete"),
	),
}
