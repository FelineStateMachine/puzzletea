package app

import (
	"log"

	"github.com/FelineStateMachine/puzzletea/stats"
	"github.com/FelineStateMachine/puzzletea/theme"
	"github.com/FelineStateMachine/puzzletea/ui"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	"github.com/charmbracelet/glamour"
)

const (
	helpPanelInsetX         = 2
	helpPanelInsetY         = 1
	helpPanelHorizontalTrim = 6
	helpPanelVerticalTrim   = 8
)

func helpViewportSize(width, height int) (int, int) {
	panelWidth := max(width-(helpPanelInsetX*2), 1)
	panelHeight := max(height-(helpPanelInsetY*2), 1)
	contentWidth := max(panelWidth-helpPanelHorizontalTrim, 1)
	contentHeight := max(panelHeight-helpPanelVerticalTrim, 1)
	return contentWidth, contentHeight
}

func helpSelectListSize(width, height int, l list.Model) (int, int) {
	contentWidth, contentHeight := helpViewportSize(width, height)
	listWidth := min(contentWidth, 64)
	listHeight := min(contentHeight, ui.ListHeight(l))
	return listWidth, listHeight
}

func statsViewportSize(width, height int, cards []stats.Card) (int, int) {
	contentWidth, _ := helpViewportSize(width, height)
	panelHeight := max(height-(helpPanelInsetY*2), 1)
	contentHeight := max(panelHeight-stats.StaticHeight(cards), 1)
	return contentWidth, contentHeight
}

func (m model) updateHelpDetailViewport() model {
	helpWidth, helpHeight := helpViewportSize(m.width, m.height)
	palette := theme.Current()
	themeKey := helpMarkdownThemeKey(palette)
	if m.help.renderer == nil || m.help.rendererWidth != helpWidth || m.help.rendererTheme != themeKey {
		renderer, err := glamour.NewTermRenderer(
			glamour.WithStyles(helpMarkdownStyle(palette)),
			glamour.WithWordWrap(helpWidth),
			glamour.WithChromaFormatter("terminal16m"),
		)
		if err != nil {
			log.Printf("failed to create help renderer: %v", err)
			m.help.renderer = nil
			m.help.rendererWidth = 0
			m.help.rendererTheme = ""
		} else {
			m.help.renderer = renderer
			m.help.rendererWidth = helpWidth
			m.help.rendererTheme = themeKey
		}
	}

	rendered := m.help.category.Help
	if m.help.renderer != nil {
		out, err := m.help.renderer.Render(m.help.category.Help)
		if err != nil {
			log.Printf("failed to render help: %v", err)
		} else {
			rendered = out
		}
	}

	m.help.viewport = viewport.New(
		viewport.WithWidth(helpWidth),
		viewport.WithHeight(helpHeight),
	)
	m.help.viewport.SetContent(rendered)
	return m
}

func (m model) updateStatsViewport() model {
	statsWidth, statsHeight := statsViewportSize(m.width, m.height, m.stats.cards)
	m.stats.viewport.SetWidth(statsWidth)
	m.stats.viewport.SetHeight(statsHeight)
	m.stats.viewport.SetContent(ui.RenderStatsCardGrid(m.stats.cards, statsWidth))
	return m
}
