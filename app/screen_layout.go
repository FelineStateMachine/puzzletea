package app

import (
	"github.com/FelineStateMachine/puzzletea/registry"
	"github.com/FelineStateMachine/puzzletea/stats"
	"github.com/FelineStateMachine/puzzletea/theme"
	"github.com/FelineStateMachine/puzzletea/ui"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	"github.com/FelineStateMachine/puzzletea/internal/markdown"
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

func helpDetailViewport(entry registry.Entry, width, height int) viewport.Model {
	helpWidth, helpHeight := helpViewportSize(width, height)
	vp := viewport.New(
		viewport.WithWidth(helpWidth),
		viewport.WithHeight(helpHeight),
	)
	vp.SetContent(markdown.Render(entry.Help, helpWidth, theme.Current()))
	return vp
}

func (s statsState) resized(width, height int) statsState {
	statsWidth, statsHeight := statsViewportSize(width, height, s.cards)
	s.viewport.SetWidth(statsWidth)
	s.viewport.SetHeight(statsHeight)
	s.viewport.SetContent(ui.RenderStatsCardGrid(s.cards, statsWidth))
	return s
}
