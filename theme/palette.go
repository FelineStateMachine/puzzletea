package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Palette holds the semantic color tokens derived from a terminal color scheme.
// Every style in the application reads from the active palette via [Current].
//
// All ANSI-sourced tokens are foreground/text-role colors.  Background-role
// colors (AccentBG, SuccessBG, ErrorBG, SelectionBG, HighlightBG) are derived
// by blending a FG-role color toward BG or Surface, so they always match the
// theme's luminance range.
type Palette struct {
	BG      color.Color // main background (theme Background)
	FG      color.Color // primary text (theme Foreground)
	Surface color.Color // subtle elevation (crosshair BG tint)

	Accent     color.Color // primary accent (ANSI 3 — yellow)
	AccentSoft color.Color // muted accent (ANSI 11 — brightYellow)
	AccentText color.Color // text on AccentBG (ANSI 7 — white)

	TextDim color.Color // secondary / muted text (derived)

	Border color.Color // borders, separators (ANSI 0 — black)

	Success       color.Color // success/solved FG text (ANSI 2 — green)
	SuccessBorder color.Color // solved border FG (ANSI 10 — brightGreen)
	SolvedFG      color.Color // high-contrast text on state BGs (ANSI 15 — brightWhite)
	Error         color.Color // conflict/error FG text (ANSI 1 — red)
	Info          color.Color // hints, informational text (ANSI 4 — blue)
	Given         color.Color // immutable/provided cell FG (ANSI 5 — purple)
	Linked        color.Color // connected/related element FG (ANSI 6 — cyan)
	Highlight     color.Color // selection/highlight FG (ANSI 14 — brightCyan)
	Secondary     color.Color // second value type (ANSI 12 — brightBlue)
	Tertiary      color.Color // third differentiator (ANSI 13 — brightPurple)

	AccentBG    color.Color // cursor / active element BG
	SuccessBG   color.Color // solved cell BG
	ErrorBG     color.Color // conflict cell BG
	SelectionBG color.Color // drag / selection BG
	HighlightBG color.Color // adjacent / neighbor highlight BG

	// Full 16-color ANSI palette for puzzle-specific use (e.g. shikaku rects).
	// Order: black, red, green, yellow, blue, purple, cyan, white,
	//        brightBlack..brightWhite.
	ANSI [16]color.Color
}

// ThemeColors returns a curated slice of distinct, colorful palette colors
// suitable for differentiating themed UI elements (cards, hover bars, puzzle
// regions, etc). The colors are drawn from chromatic ANSI slots (skipping
// black/white/gray), giving up to 10 visually distinct options per theme.
func (p Palette) ThemeColors() []color.Color {
	return []color.Color{
		p.ANSI[3],
		p.ANSI[4],
		p.ANSI[2],
		p.ANSI[5],
		p.ANSI[6],
		p.ANSI[1],
		p.ANSI[11],
		p.ANSI[12],
		p.ANSI[14],
		p.ANSI[13],
	}
}

const (
	blendAccentBG    = 0.45
	blendSuccessBG   = 0.30
	blendErrorBG     = 0.25
	blendSelectionBG = 0.35
	blendHighlightBG = 0.30
)

func derivePalette(t Theme) Palette {
	bg := lipgloss.Color(t.Background)
	fg := lipgloss.Color(t.Foreground)

	ansi := [16]color.Color{
		lipgloss.Color(t.Black),
		lipgloss.Color(t.Red),
		lipgloss.Color(t.Green),
		lipgloss.Color(t.Yellow),
		lipgloss.Color(t.Blue),
		lipgloss.Color(t.Purple),
		lipgloss.Color(t.Cyan),
		lipgloss.Color(t.White),
		lipgloss.Color(t.BrightBlack),
		lipgloss.Color(t.BrightRed),
		lipgloss.Color(t.BrightGreen),
		lipgloss.Color(t.BrightYellow),
		lipgloss.Color(t.BrightBlue),
		lipgloss.Color(t.BrightPurple),
		lipgloss.Color(t.BrightCyan),
		lipgloss.Color(t.BrightWhite),
	}

	surface := ansi[8]
	textDim := MidTone(bg, fg)
	border := ansi[0]

	if contrastRatio(border, bg) < 1.5 {
		border = surface
	}

	accent := ansi[3]
	success := ansi[2]
	errorFG := ansi[1]
	linked := ansi[6]
	highlight := ansi[14]
	secondary := ansi[12]
	highlightSrc := linked
	_ = highlightSrc

	accentBG := Blend(bg, accent, blendAccentBG)
	successBG := Blend(bg, success, blendSuccessBG)
	errorBG := Blend(bg, errorFG, blendErrorBG)
	selectionBG := Blend(surface, highlight, blendSelectionBG)
	highlightBG := Blend(surface, linked, blendHighlightBG)

	p := Palette{
		BG:      bg,
		FG:      fg,
		Surface: surface,

		Accent:     accent,
		AccentSoft: ansi[11],
		AccentText: ansi[7],

		TextDim: textDim,
		Border:  border,

		Success:       success,
		SuccessBorder: ansi[10],
		SolvedFG:      ansi[15],
		Error:         errorFG,
		Info:          ansi[12],
		Given:         ansi[13],
		Linked:        linked,
		Highlight:     highlight,
		Secondary:     secondary,
		Tertiary:      ansi[5],

		AccentBG:    accentBG,
		SuccessBG:   successBG,
		ErrorBG:     errorBG,
		SelectionBG: selectionBG,
		HighlightBG: highlightBG,

		ANSI: ansi,
	}

	return enforcePaletteContrast(p)
}

func enforcePaletteContrast(p Palette) Palette {
	p.Accent = ensurePairContrast(p.Accent, p.BG, p, minContrastNormal)
	p.AccentSoft = ensurePairContrast(p.AccentSoft, p.BG, p, minContrastNormal)
	p.FG = ensurePairContrast(p.FG, p.BG, p, minContrastNormal)
	p.TextDim = ensurePairContrast(p.TextDim, p.BG, p, minContrastNormal)
	p.Info = ensurePairContrast(p.Info, p.BG, p, minContrastNormal)
	p.Error = ensurePairContrast(p.Error, p.BG, p, minContrastNormal)
	p.Success = ensurePairContrast(p.Success, p.BG, p, minContrastNormal)
	p.Given = ensurePairContrast(p.Given, p.BG, p, minContrastNormal)
	p.Linked = ensurePairContrast(p.Linked, p.BG, p, minContrastNormal)
	p.Secondary = ensurePairContrast(p.Secondary, p.BG, p, minContrastNormal)
	p.Tertiary = ensurePairContrast(p.Tertiary, p.BG, p, minContrastNormal)
	p.Highlight = ensurePairContrast(p.Highlight, p.BG, p, minContrastNormal)

	p.AccentBG = Blend(p.BG, p.Accent, blendAccentBG)
	p.SuccessBG = Blend(p.BG, p.Success, blendSuccessBG)
	p.ErrorBG = Blend(p.BG, p.Error, blendErrorBG)
	p.SelectionBG = Blend(p.Surface, p.Highlight, blendSelectionBG)
	p.HighlightBG = Blend(p.Surface, p.Linked, blendHighlightBG)

	p.AccentText = ensurePairContrast(p.AccentText, p.AccentBG, p, minContrastLarge)
	p.SolvedFG = ensurePairContrast(p.SolvedFG, p.SuccessBG, p, minContrastNormal)
	p.SuccessBorder = ensurePairContrast(p.SuccessBorder, p.SuccessBG, p, minContrastLarge)

	return p
}
