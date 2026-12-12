package app

import (
	"fmt"

	"github.com/FelineStateMachine/puzzletea/theme"
	"github.com/FelineStateMachine/puzzletea/ui"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
	v := tea.NewView(m.viewContent())
	v.AltScreen = true
	v.ReportFocus = m.state == gameView
	switch m.state {
	case gameView, createView, exportView, mainMenuView, continueView:
		v.MouseMode = tea.MouseModeCellMotion
		v.KeyboardEnhancements.ReportEventTypes = true
	}
	return v
}

func (m model) viewContent() string {
	if m.state == gameView {
		return m.renderGameView()
	}

	screen := m.activeScreen()
	if screen == nil {
		return fmt.Sprintf("unknown state: %d", m.state)
	}
	return screen.View(m.notice)
}

func weeklyViewContent(w weeklyState) string {
	title := "Weekly Gauntlet — " + weeklyPanelTitle(w.cursor)
	if len(w.rows) == 0 {
		body := "No completed puzzles for this week yet."
		if isCurrentWeeklySelection(w.cursor) {
			body = "No weekly puzzles are available."
		}
		return ui.Panel(
			title,
			body,
			"←/→ week • esc back",
		)
	}

	footer := "←/→ week • enter open • esc back"
	if !isCurrentWeeklySelection(w.cursor) {
		footer = "←/→ week • enter review • esc back"
	}
	if pg := ui.TablePagination(w.table); pg != "" {
		footer = pg + "  " + footer
	}

	description := w.table.View()
	if !isCurrentWeeklySelection(w.cursor) {
		description = lipgloss.JoinVertical(
			lipgloss.Left,
			ui.DimItemStyle().Render("Review only: completed puzzles from this week."),
			"",
			description,
		)
	}

	return ui.Panel(title, description, footer)
}

func themeSelectViewContent(width, height int, thm themeState, notice noticeState) string {
	p := theme.Current()

	themeName := theme.DefaultThemeName
	if item, ok := thm.list.SelectedItem().(ui.MenuItem); ok {
		themeName = item.ItemTitle
	}

	const panelChrome = 8
	innerH := height - panelChrome
	innerH = max(innerH, 10)

	listView := thm.list.View()

	previewBorder := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.Border).
		Padding(1, 2)

	preview := theme.PreviewPanel(themeName, innerH-4)
	previewBox := previewBorder.Render(preview)

	body := lipgloss.JoinHorizontal(lipgloss.Top, listView, "  ", previewBox)

	panel := ui.Panel(
		"Select Theme",
		appendNoticeContent(width, notice, body),
		"↑/↓ navigate • / filter • enter select • esc back",
	)
	return ui.CenterView(width, height, panel)
}
