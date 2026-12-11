package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// DefaultThemeName is the name of the built-in earth-tone palette that ships
// with PuzzleTea. When no theme is configured, this palette is active.
const DefaultThemeName = "PuzzleTea Default"

func defaultPalette() Palette {
	bg := lipgloss.Color("#262626")
	fg := lipgloss.Color("#d0d0d0")
	surface := lipgloss.Color("#3a3a3a")

	accent := lipgloss.Color("#cc8844")
	accentSoft := lipgloss.Color("#cc9966")
	accentText := lipgloss.Color("#e4e4e4")
	success := lipgloss.Color("#55aa55")
	successBorder := lipgloss.Color("#99cc33")
	solvedFG := lipgloss.Color("#eeeeee")
	errorFG := lipgloss.Color("#cc3333")
	info := lipgloss.Color("#bb8844")
	given := lipgloss.Color("#993399")
	linked := lipgloss.Color("#cc9933")
	highlight := lipgloss.Color("#99cccc")
	secondary := lipgloss.Color("#cccc99")
	tertiary := lipgloss.Color("#99cc99")

	p := Palette{
		BG:      bg,
		FG:      fg,
		Surface: surface,

		Accent:     accent,
		AccentSoft: accentSoft,
		AccentText: accentText,
		TextDim:    lipgloss.Color("#949494"),
		Border:     lipgloss.Color("#585858"),

		Success:       success,
		SuccessBorder: successBorder,
		SolvedFG:      solvedFG,
		Error:         errorFG,
		Info:          info,
		Given:         given,
		Linked:        linked,
		Highlight:     highlight,
		Secondary:     secondary,
		Tertiary:      tertiary,

		AccentBG:    Blend(bg, accent, blendAccentBG),
		SuccessBG:   Blend(bg, success, blendSuccessBG),
		ErrorBG:     Blend(bg, errorFG, blendErrorBG),
		SelectionBG: Blend(surface, highlight, blendSelectionBG),
		HighlightBG: Blend(surface, linked, blendHighlightBG),

		ANSI: [16]color.Color{
			lipgloss.Color("#262626"),
			lipgloss.Color("#cc3333"),
			lipgloss.Color("#55aa55"),
			lipgloss.Color("#cc8844"),
			lipgloss.Color("#bb8844"),
			lipgloss.Color("#993399"),
			lipgloss.Color("#cc9933"),
			lipgloss.Color("#d0d0d0"),
			lipgloss.Color("#949494"),
			lipgloss.Color("#cc6666"),
			lipgloss.Color("#99cc33"),
			lipgloss.Color("#cc9966"),
			lipgloss.Color("#cccc99"),
			lipgloss.Color("#99cc99"),
			lipgloss.Color("#99cccc"),
			lipgloss.Color("#eeeeee"),
		},
	}
	return enforcePaletteContrast(p)
}
