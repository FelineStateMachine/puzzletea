package sudokurgb

import (
	"charm.land/lipgloss/v2"
	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/theme"
)

func boxConflictCellStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(theme.TextOnBG(game.ConflictBG())).
		Background(game.ConflictBG())
}
