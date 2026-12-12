package app

import (
	"fmt"
	"strings"

	"github.com/FelineStateMachine/puzzletea/store"
	"github.com/FelineStateMachine/puzzletea/theme"
	"github.com/FelineStateMachine/puzzletea/ui"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// savedTab selects which saved games the browser lists.
type savedTab int

const (
	savedTabUnfinished savedTab = iota
	savedTabCompleted
	savedTabAll
	savedTabCount
)

func (t savedTab) title() string {
	switch t {
	case savedTabUnfinished:
		return "In progress"
	case savedTabCompleted:
		return "Completed"
	default:
		return "All"
	}
}

func (t savedTab) includes(rec store.GameRecord) bool {
	switch t {
	case savedTabUnfinished:
		return isUnfinished(rec)
	case savedTabCompleted:
		return rec.Status == store.StatusCompleted
	default:
		return true
	}
}

const (
	// savedPanelChromeX is the panel border and padding on both sides, plus
	// a one-cell margin so the frame never touches the terminal edge.
	savedPanelChromeX = 12
	// savedPanelChromeY is every row of the panel that is not a table row:
	// frame, title, tabs, filter line, table header, and footer.
	savedPanelChromeY = 17
	savedMinRows      = 3
)

// continueState is the saved-games browser: every saved game, narrowed by a
// status tab and a text filter.
type continueState struct {
	table table.Model
	// all is every saved game, newest first.
	all []store.GameRecord
	// games is what the table lists, after the tab and filter.
	games     []store.GameRecord
	tab       savedTab
	filter    textinput.Model
	filtering bool
	// pendingAbandon is the game awaiting a second key press to abandon.
	pendingAbandon int64
	showHelp       bool
}

func newContinueState(all []store.GameRecord, width, height int) continueState {
	filter := textinput.New()
	filter.Prompt = "/ "
	filter.Placeholder = "name, game, or status"
	filter.CharLimit = 40

	state := continueState{all: all, filter: filter, tab: savedTabAll}
	if _, ok := latestUnfinished(all); ok {
		state.tab = savedTabUnfinished
	}
	return state.rebuilt(width, height)
}

func (c continueState) count(tab savedTab) int {
	n := 0
	for _, rec := range c.all {
		if tab.includes(rec) {
			n++
		}
	}
	return n
}

func (c continueState) matches(rec store.GameRecord) bool {
	if !c.tab.includes(rec) {
		return false
	}
	query := strings.ToLower(strings.TrimSpace(c.filter.Value()))
	if query == "" {
		return true
	}
	haystack := strings.ToLower(strings.Join([]string{
		rec.Name, rec.GameType, ui.FormatStatus(rec.Status), ui.FormatElo(rec),
	}, " "))
	for _, term := range strings.Fields(query) {
		if !strings.Contains(haystack, term) {
			return false
		}
	}
	return true
}

// rebuilt recomputes the listed games and the table for the current tab,
// filter, and terminal size, keeping the cursor on the same game.
func (c continueState) rebuilt(width, height int) continueState {
	var selectedID int64
	if rec, ok := c.selected(); ok {
		selectedID = rec.ID
	}
	cursor := c.table.Cursor()

	c.games = c.games[:0:0]
	for _, rec := range c.all {
		if c.matches(rec) {
			c.games = append(c.games, rec)
		}
	}

	layout := ui.NewSavedTableLayout(max(width-savedPanelChromeX, 1))
	visibleRows := min(max(height-savedPanelChromeY, savedMinRows), ui.MaxTableRows)
	c.table = ui.NewSavedTable(layout, c.games, visibleRows)
	c.filter.SetWidth(max(layout.Width()-lipgloss.Width(c.filter.Prompt)-1, 8))

	for i, rec := range c.games {
		if rec.ID == selectedID {
			cursor = i
			break
		}
	}
	c.table.SetCursor(cursor)
	return c
}

func (c continueState) selected() (store.GameRecord, bool) {
	idx := c.table.Cursor()
	if idx < 0 || idx >= len(c.games) {
		return store.GameRecord{}, false
	}
	return c.games[idx], true
}

func (c continueState) pendingRecord() (store.GameRecord, bool) {
	if c.pendingAbandon == 0 {
		return store.GameRecord{}, false
	}
	for _, rec := range c.all {
		if rec.ID == c.pendingAbandon {
			return rec, true
		}
	}
	return store.GameRecord{}, false
}

type continueScreen struct {
	width  int
	height int
	cont   continueState
}

func (s continueScreen) Resize(width, height int) screenModel {
	s.width = width
	s.height = height
	s.cont = s.cont.rebuilt(width, height)
	return s
}

func (s continueScreen) rebuild() continueScreen {
	s.cont = s.cont.rebuilt(s.width, s.height)
	return s
}

func (s continueScreen) Update(msg tea.Msg) (screenModel, tea.Cmd, screenAction) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if s.cont.filtering {
			return s.updateFiltering(msg)
		}
		return s.updateBrowsing(msg)
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			s.cont.table.MoveUp(1)
		case tea.MouseWheelDown:
			s.cont.table.MoveDown(1)
		}
		return s, nil, nil
	}

	var cmd tea.Cmd
	if s.cont.filtering {
		s.cont.filter, cmd = s.cont.filter.Update(msg)
	}
	return s, cmd, nil
}

func (s continueScreen) updateFiltering(msg tea.KeyPressMsg) (screenModel, tea.Cmd, screenAction) {
	switch {
	case key.Matches(msg, savedKeys.Clear):
		s.cont.filter.SetValue("")
		s.cont.filter.Blur()
		s.cont.filtering = false
		return s.rebuild(), nil, nil
	case key.Matches(msg, savedKeys.Apply):
		s.cont.filter.Blur()
		s.cont.filtering = false
		return s, nil, nil
	case msg.String() == "up", msg.String() == "down":
		var cmd tea.Cmd
		s.cont.table, cmd = s.cont.table.Update(msg)
		return s, cmd, nil
	}

	before := s.cont.filter.Value()
	var cmd tea.Cmd
	s.cont.filter, cmd = s.cont.filter.Update(msg)
	if s.cont.filter.Value() != before {
		s = s.rebuild()
		s.cont.table.GotoTop()
	}
	return s, cmd, nil
}

func (s continueScreen) updateBrowsing(msg tea.KeyPressMsg) (screenModel, tea.Cmd, screenAction) {
	if s.cont.pendingAbandon != 0 {
		id := s.cont.pendingAbandon
		s.cont.pendingAbandon = 0
		if key.Matches(msg, savedKeys.Abandon) {
			return s, nil, abandonSavedGameAction{id: id}
		}
		return s, nil, nil
	}

	switch {
	case key.Matches(msg, savedKeys.Back):
		if s.cont.filter.Value() != "" {
			s.cont.filter.SetValue("")
			return s.rebuild(), nil, nil
		}
		return s, nil, backAction{target: mainMenuView}
	case key.Matches(msg, savedKeys.Open):
		if rec, ok := s.cont.selected(); ok {
			return s, nil, continueEnterAction{record: rec}
		}
		return s, nil, nil
	case key.Matches(msg, savedKeys.Filter):
		s.cont.filtering = true
		return s, s.cont.filter.Focus(), nil
	case key.Matches(msg, savedKeys.NextTab):
		s.cont.tab = (s.cont.tab + 1) % savedTabCount
		s = s.rebuild()
		s.cont.table.GotoTop()
		return s, nil, nil
	case key.Matches(msg, savedKeys.PrevTab):
		s.cont.tab = (s.cont.tab + savedTabCount - 1) % savedTabCount
		s = s.rebuild()
		s.cont.table.GotoTop()
		return s, nil, nil
	case key.Matches(msg, savedKeys.Abandon):
		if rec, ok := s.cont.selected(); ok && isUnfinished(rec) {
			s.cont.pendingAbandon = rec.ID
		}
		return s, nil, nil
	case key.Matches(msg, savedKeys.Help):
		s.cont.showHelp = !s.cont.showHelp
		return s, nil, nil
	}

	var cmd tea.Cmd
	s.cont.table, cmd = s.cont.table.Update(msg)
	return s, cmd, nil
}

func (s continueScreen) View(notice noticeState) string {
	if len(s.cont.all) == 0 {
		return renderPanelView(s.width, s.height, notice, "Saved Games", "No saved games yet.",
			ui.HelpLine(0, savedKeys.Back))
	}

	layout := ui.NewSavedTableLayout(max(s.width-savedPanelChromeX, 1))
	body := lipgloss.JoinVertical(lipgloss.Left,
		s.tabsView(layout.Width()),
		s.filterView(),
		s.listView(),
	)
	body = lipgloss.NewStyle().Width(layout.Width()).Render(body)
	footer := lipgloss.NewStyle().MaxWidth(layout.Width()).Render(s.footerView(layout.Width()))
	return renderPanelView(s.width, s.height, notice, "Saved Games", body, footer)
}

// tabsView renders the status tabs, with the table position at the right
// edge when there is room for it.
func (s continueScreen) tabsView(width int) string {
	p := theme.Current()
	active := lipgloss.NewStyle().Bold(true).Underline(true).Foreground(p.Accent)
	inactive := lipgloss.NewStyle().Foreground(p.FG)
	count := lipgloss.NewStyle().Foreground(p.TextDim)

	tabs := make([]string, 0, savedTabCount)
	for tab := range savedTabCount {
		style := inactive
		if tab == s.cont.tab {
			style = active
		}
		tabs = append(tabs, style.Render(tab.title())+count.Render(fmt.Sprintf(" %d", s.cont.count(tab))))
	}
	line := strings.Join(tabs, "    ")
	if len(s.cont.games) == 0 {
		return line
	}
	position := ui.TablePagination(s.cont.table)
	gap := width - lipgloss.Width(line) - lipgloss.Width(position)
	if position == "" || gap < 2 {
		return line
	}
	return line + strings.Repeat(" ", gap) + position
}

func (s continueScreen) filterView() string {
	switch {
	case s.cont.filtering:
		return s.cont.filter.View()
	case s.cont.filter.Value() != "":
		return ui.DimItemStyle().Render(fmt.Sprintf("/ %s  (%d found)", s.cont.filter.Value(), len(s.cont.games)))
	default:
		return ""
	}
}

func (s continueScreen) listView() string {
	if len(s.cont.games) > 0 {
		return s.cont.table.View()
	}
	message := "Nothing here yet."
	if s.cont.filter.Value() != "" {
		message = "No games match that filter."
	}
	return "\n" + ui.DimItemStyle().Render(message)
}

func (s continueScreen) footerView(width int) string {
	if rec, ok := s.cont.pendingRecord(); ok {
		return lipgloss.NewStyle().Foreground(theme.Current().Error).
			Render(fmt.Sprintf("Abandon %s? x again to confirm, any other key cancels", rec.Name))
	}

	if s.cont.showHelp && !s.cont.filtering {
		return ui.HelpColumns(width, savedKeys.FullHelp()...)
	}

	bindings := savedKeys.ShortHelp()
	if s.cont.filtering {
		bindings = savedKeys.FilterHelp()
	}
	return ui.HelpLine(width, bindings...)
}

// refreshSavedGames reloads the browser from the store, keeping its tab,
// filter, and cursor.
func (m model) refreshSavedGames() model {
	state := m.cont
	if screen, ok := m.screens[continueView].(continueScreen); ok {
		state = screen.cont
	}
	state.all = m.listSavedGames()
	state.pendingAbandon = 0
	m.cont = state.rebuilt(m.width, m.height)
	return m.initScreen(continueView)
}

// abandonSavedGameAction marks an unfinished game abandoned, which removes
// it from the browser.
type abandonSavedGameAction struct {
	id int64
}

func (a abandonSavedGameAction) applyToModel(m model) (model, tea.Cmd) {
	if m.store == nil {
		return m, nil
	}
	name := ""
	for _, rec := range m.listSavedGames() {
		if rec.ID == a.id {
			name = rec.Name
			break
		}
	}
	if err := m.store.UpdateStatus(a.id, store.StatusAbandoned); err != nil {
		return m.setErrorf("Could not abandon puzzle: %v", err), nil
	}
	m = m.refreshSavedGames()
	return m.setSuccessf("Abandoned %s.", name), nil
}
