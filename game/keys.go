package game

import "charm.land/bubbles/v2/key"

// CursorKeyMap defines the shared cursor movement key bindings.
type CursorKeyMap struct {
	Up    key.Binding
	Down  key.Binding
	Left  key.Binding
	Right key.Binding
}

// DefaultCursorKeyMap provides the standard cursor movement bindings.
var DefaultCursorKeyMap = CursorKeyMap{
	Up: key.NewBinding(
		key.WithKeys("k", "up", "w"),
		key.WithHelp("↑/w/k", "Up"),
	),
	Down: key.NewBinding(
		key.WithKeys("j", "down", "s"),
		key.WithHelp("↓/s/j", "Down"),
	),
	Left: key.NewBinding(
		key.WithKeys("h", "left", "a"),
		key.WithHelp("←/a/h", "Left"),
	),
	Right: key.NewBinding(
		key.WithKeys("l", "right", "d"),
		key.WithHelp("→/d/l", "Right"),
	),
}

// LimitTo enables only the moves that keep cursor on a board whose last
// column is maxX and last row is maxY.
func (k *CursorKeyMap) LimitTo(cursor Cursor, maxX, maxY int) {
	k.Up.SetEnabled(cursor.Y > 0)
	k.Down.SetEnabled(cursor.Y < maxY)
	k.Left.SetEnabled(cursor.X > 0)
	k.Right.SetEnabled(cursor.X < maxX)
}
