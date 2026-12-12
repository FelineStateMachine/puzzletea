package game

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

type Cursor struct {
	X, Y int
}

// Move updates the cursor position based on the key message and bounds.
// Returns true if the cursor moved.
func (c *Cursor) Move(keys CursorKeyMap, msg tea.KeyPressMsg, maxX, maxY int) bool {
	switch {
	case key.Matches(msg, keys.Up):
		if c.Y > 0 {
			c.Y--
			return true
		}
	case key.Matches(msg, keys.Down):
		if c.Y < maxY {
			c.Y++
			return true
		}
	case key.Matches(msg, keys.Left):
		if c.X > 0 {
			c.X--
			return true
		}
	case key.Matches(msg, keys.Right):
		if c.X < maxX {
			c.X++
			return true
		}
	}
	return false
}

// CursorCellText marks the cursor inside a DynamicGridCellWidth-wide cell by
// swapping the cell's padding spaces for the cursor glyphs. Text without
// padding on either side comes back unchanged.
func CursorCellText(text string) string {
	runes := []rune(text)
	if len(runes) != DynamicGridCellWidth {
		return text
	}
	last := DynamicGridCellWidth - 1
	switch {
	case runes[0] == ' ' && runes[last] == ' ':
		return CursorLeft + string(runes[1:last]) + CursorRight
	case runes[last] == ' ':
		return CursorLeft + string(runes[:last])
	case runes[0] == ' ':
		return string(runes[1:]) + CursorRight
	default:
		return text
	}
}
