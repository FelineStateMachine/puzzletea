package app

import (
	"time"

	"github.com/FelineStateMachine/puzzletea/ui"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

type weeklyScreen struct {
	width  int
	height int
	weekly weeklyState
}

func (s weeklyScreen) Resize(width, height int) screenModel {
	s.width = width
	s.height = height
	s.weekly.table.SetWidth(min(width, ui.WeeklyTableWidth()))
	s.weekly.table.SetHeight(ui.TableHeight(ui.WeeklyVisibleRows(height)))
	return s
}

// refresh reloads the shown week, so a game just played shows its status.
func (s weeklyScreen) refresh(m model) (screenModel, error) {
	w, err := m.loadWeekly(s.weekly.cursor)
	s.weekly = w
	return s, err
}

func (s weeklyScreen) Update(msg tea.Msg) (screenModel, tea.Cmd, screenAction) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if ok {
		switch {
		case key.Matches(keyMsg, rootKeys.Escape):
			return s, nil, backAction{target: mainMenuView}
		case key.Matches(keyMsg, rootKeys.Enter):
			idx := s.weekly.table.Cursor()
			if idx < 0 || idx >= len(s.weekly.rows) {
				return s, nil, nil
			}
			return s, nil, openWeeklyRowAction{row: s.weekly.rows[idx]}
		case keyMsg.String() == "left" || keyMsg.String() == "h":
			return s, nil, showWeekAction{cursor: shiftWeekCursor(s.weekly.cursor, -1)}
		case keyMsg.String() == "right" || keyMsg.String() == "l":
			return s, nil, showWeekAction{cursor: shiftWeekCursor(s.weekly.cursor, 1)}
		}
	}

	var cmd tea.Cmd
	s.weekly.table, cmd = s.weekly.table.Update(msg)
	return s, cmd, nil
}

func (s weeklyScreen) View(notice noticeState) string {
	return centerContentWithNotice(s.width, s.height, notice, weeklyViewContent(s.weekly))
}

type showWeekAction struct {
	cursor time.Time
}

func (a showWeekAction) applyToModel(m model) (model, tea.Cmd) {
	return m.showWeek(a.cursor), nil
}

type openWeeklyRowAction struct {
	row weeklyRow
}

func (a openWeeklyRowAction) applyToModel(m model) (model, tea.Cmd) {
	return m.openWeeklyRow(a.row)
}
