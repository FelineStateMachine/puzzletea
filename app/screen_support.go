package app

import (
	"github.com/FelineStateMachine/puzzletea/registry"
	"github.com/FelineStateMachine/puzzletea/theme"
	"github.com/FelineStateMachine/puzzletea/ui"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

type helpSelectScreen struct {
	width  int
	height int
	list   list.Model
}

func newHelpSelectScreen() helpSelectScreen {
	return helpSelectScreen{list: ui.InitList(gameCategoryItems, "How to Play")}
}

func (s helpSelectScreen) Resize(width, height int) screenModel {
	s.width = width
	s.height = height
	listWidth, listHeight := helpSelectListSize(width, height, s.list)
	s.list.SetSize(listWidth, listHeight)
	return s
}

func (s helpSelectScreen) Update(msg tea.Msg) (screenModel, tea.Cmd, screenAction) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if ok {
		switch {
		case key.Matches(keyMsg, rootKeys.Enter):
			entry, _ := selectedCategoryEntry(s.list.SelectedItem())
			return s, nil, helpSelectEnterAction{entry: entry}
		case key.Matches(keyMsg, rootKeys.Escape):
			return s, nil, backAction{target: mainMenuView}
		}
	}

	var cmd tea.Cmd
	s.list, cmd = s.list.Update(msg)
	return s, cmd, nil
}

func (s helpSelectScreen) View(notice noticeState) string {
	return renderPanelView(s.width, s.height, notice,
		"How to Play",
		s.list.View(),
		"↑/↓ navigate • enter select • esc back",
	)
}

type helpDetailScreen struct {
	width    int
	height   int
	entry    registry.Entry
	viewport viewport.Model
}

func (s helpDetailScreen) Resize(width, height int) screenModel {
	s.width = width
	s.height = height
	s.viewport = helpDetailViewport(s.entry, width, height)
	return s
}

func (s helpDetailScreen) Update(msg tea.Msg) (screenModel, tea.Cmd, screenAction) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if ok && key.Matches(keyMsg, rootKeys.Escape) {
		return s, nil, backAction{target: helpSelectView}
	}

	var cmd tea.Cmd
	s.viewport, cmd = s.viewport.Update(msg)
	return s, cmd, nil
}

func (s helpDetailScreen) View(notice noticeState) string {
	return renderPanelView(s.width, s.height, notice,
		s.entry.Definition.Name+" — Guide",
		s.viewport.View(),
		"↑/↓ scroll • esc back",
	)
}

type statsScreen struct {
	width  int
	height int
	stats  statsState
}

func (s statsScreen) Resize(width, height int) screenModel {
	s.width = width
	s.height = height
	s.stats = s.stats.resized(width, height)
	return s
}

func (s statsScreen) Update(msg tea.Msg) (screenModel, tea.Cmd, screenAction) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if ok && key.Matches(keyMsg, rootKeys.Escape) {
		return s, nil, backAction{target: mainMenuView}
	}

	var cmd tea.Cmd
	s.stats.viewport, cmd = s.stats.viewport.Update(msg)
	return s, cmd, nil
}

func (s statsScreen) View(notice noticeState) string {
	return renderStatsView(s.stats, s.width, s.height, notice)
}

type themeSelectScreen struct {
	width  int
	height int
	theme  themeState
}

func (s themeSelectScreen) Resize(width, height int) screenModel {
	const maxVisibleItems = 8
	menuW := min(width, 64)
	listW := min(menuW, theme.MaxNameLen+4)
	s.width = width
	s.height = height
	s.theme.list.SetSize(listW, min(height, maxVisibleItems*3))
	return s
}

func (s themeSelectScreen) Update(msg tea.Msg) (screenModel, tea.Cmd, screenAction) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if ok {
		switch {
		case s.theme.list.SettingFilter() && s.theme.list.FilterValue() == "" && key.Matches(keyMsg, rootKeys.Enter):
			s.theme.list.ResetFilter()
			return s, nil, nil
		case s.theme.list.SettingFilter() && key.Matches(keyMsg, rootKeys.Enter):
		case s.theme.list.FilterState() != list.Unfiltered && key.Matches(keyMsg, rootKeys.Escape):
		case key.Matches(keyMsg, rootKeys.Enter):
			item, ok := s.theme.list.SelectedItem().(ui.MenuItem)
			if !ok {
				return s, nil, nil
			}
			return s, nil, confirmThemeAction{name: item.ItemTitle}
		case key.Matches(keyMsg, rootKeys.Escape):
			return s, nil, backAction{target: mainMenuView}
		}
	}

	prev := s.theme.list.Index()
	var cmd tea.Cmd
	s.theme.list, cmd = s.theme.list.Update(msg)
	if s.theme.list.Index() != prev {
		if item, ok := s.theme.list.SelectedItem().(ui.MenuItem); ok {
			return s, cmd, previewThemeAction{name: item.ItemTitle}
		}
	}
	return s, cmd, nil
}

func (s themeSelectScreen) View(notice noticeState) string {
	return themeSelectViewContent(s.width, s.height, s.theme, notice)
}

// busyScreen shows a spinner while background work runs. Esc cancels it.
type busyScreen struct {
	width   int
	height  int
	spinner spinner.Model
	label   string
	cancel  screenAction
}

func (s busyScreen) Resize(width, height int) screenModel {
	s.width = width
	s.height = height
	return s
}

func (s busyScreen) Update(msg tea.Msg) (screenModel, tea.Cmd, screenAction) {
	if keyMsg, ok := msg.(tea.KeyPressMsg); ok {
		if key.Matches(keyMsg, rootKeys.Escape) {
			return s, nil, s.cancel
		}
		return s, nil, nil
	}
	var cmd tea.Cmd
	s.spinner, cmd = s.spinner.Update(msg)
	return s, cmd, nil
}

func (s busyScreen) View(notice noticeState) string {
	content := s.spinner.View() + " " + s.label
	box := ui.GeneratingFrame().Render(appendNoticeContent(s.width, notice, content))
	return ui.CenterView(s.width, s.height, box)
}

// cancelSpawnAction stops puzzle generation and returns to where it started.
type cancelSpawnAction struct{}

func (a cancelSpawnAction) applyToModel(m model) (model, tea.Cmd) {
	returnState := m.activeSpawnReturnState()
	m.cancelActiveSpawn()
	return m.showScreen(returnState), nil
}

// cancelExportAction stops a running export and returns to its form.
type cancelExportAction struct{}

func (a cancelExportAction) applyToModel(m model) (model, tea.Cmd) {
	m.cancelActiveExport()
	return m.showScreen(exportView), nil
}
