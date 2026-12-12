package sudoku

import (
	"strconv"

	"charm.land/bubbles/v2/key"
	"github.com/FelineStateMachine/puzzletea/game"
)

type KeyMap struct {
	game.CursorKeyMap
	FillValue key.Binding
	ClearCell key.Binding
}

var DefaultKeyMap = NewKeyMap(9)

// NewKeyMap returns the 9x9 board keys with digits 1 to maxValue filling a
// cell. Sudoku RGB uses it with 3.
func NewKeyMap(maxValue int) KeyMap {
	digits := make([]string, maxValue)
	for i := range digits {
		digits[i] = strconv.Itoa(i + 1)
	}
	return KeyMap{
		CursorKeyMap: game.DefaultCursorKeyMap,
		FillValue: key.NewBinding(
			key.WithKeys(digits...),
			key.WithHelp("1-"+digits[maxValue-1], "Fill"),
		),
		ClearCell: key.NewBinding(
			key.WithKeys("backspace", "delete"),
			key.WithHelp("bkspc", "Clear"),
		),
	}
}

func (m *Model) updateKeyBindings() {
	m.keys.Up.SetEnabled(m.cursor.Y > 0)
	m.keys.Down.SetEnabled(m.cursor.Y < gridSize-1)
	m.keys.Left.SetEnabled(m.cursor.X > 0)
	m.keys.Right.SetEnabled(m.cursor.X < gridSize-1)
	allowInteraction := !m.IsProvidedCell()
	m.keys.FillValue.SetEnabled(allowInteraction)
	m.keys.ClearCell.SetEnabled(allowInteraction)
}

func (m Model) IsProvidedCell() bool {
	return m.providedGrid[m.cursor.Y][m.cursor.X]
}
