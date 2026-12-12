package ui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
	"github.com/FelineStateMachine/puzzletea/theme"
)

// NewHelp returns a bubbles help model styled with the active theme, so
// every footer is rendered from the same key bindings that drive the screen.
func NewHelp(width int) help.Model {
	p := theme.Current()
	keyStyle := lipgloss.NewStyle().Foreground(p.FG)
	descStyle := lipgloss.NewStyle().Foreground(p.TextDim)
	sepStyle := lipgloss.NewStyle().Foreground(p.TextDim)

	h := help.New()
	h.ShortSeparator = " • "
	h.Styles = help.Styles{
		Ellipsis:       sepStyle,
		ShortKey:       keyStyle,
		ShortDesc:      descStyle,
		ShortSeparator: sepStyle,
		FullKey:        keyStyle,
		FullDesc:       descStyle,
		FullSeparator:  sepStyle,
	}
	if width > 0 {
		h.SetWidth(width)
	}
	return h
}

// HelpLine renders a one-line footer for the given bindings.
func HelpLine(width int, bindings ...key.Binding) string {
	return NewHelp(width).ShortHelpView(bindings)
}

// HelpColumns renders grouped bindings as side-by-side columns.
func HelpColumns(width int, groups ...[]key.Binding) string {
	return NewHelp(width).FullHelpView(groups)
}
