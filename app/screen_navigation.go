package app

import (
	"github.com/FelineStateMachine/puzzletea/ui"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

type continueScreen struct {
	width  int
	height int
	cont   continueState
}

func (s continueScreen) Resize(width, height int) screenModel {
	s.width = width
	s.height = height
	s.cont.table.SetWidth(min(width, ui.ContinueTableWidth()))
	visibleRows := min(len(s.cont.games), ui.MaxTableRows)
	s.cont.table.SetHeight(min(height, visibleRows))
	return s
}

func (s continueScreen) Update(msg tea.Msg) (screenModel, tea.Cmd, screenAction) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if ok {
		switch {
		case key.Matches(keyMsg, rootKeys.Enter):
			idx := s.cont.table.Cursor()
			if idx >= 0 && idx < len(s.cont.games) {
				return s, nil, continueEnterAction{record: s.cont.games[idx]}
			}
			return s, nil, nil
		case key.Matches(keyMsg, rootKeys.Escape):
			return s, nil, backAction{target: playMenuView}
		}
	}

	var cmd tea.Cmd
	s.cont.table, cmd = s.cont.table.Update(msg)
	return s, cmd, nil
}

func (s continueScreen) View(notice noticeState) string {
	return renderContinueView(s.cont, s.width, s.height, notice)
}

type weeklyScreen struct {
	width  int
	height int
	weekly weeklyState
}

func (s weeklyScreen) Resize(width, height int) screenModel {
	s.width = width
	s.height = height
	s.weekly.table.SetWidth(min(width, ui.WeeklyTableWidth()))
	visibleRows := min(len(s.weekly.rows), ui.MaxTableRows)
	s.weekly.table.SetHeight(min(height, visibleRows))
	return s
}

func (s weeklyScreen) Update(msg tea.Msg) (screenModel, tea.Cmd, screenAction) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if ok {
		switch {
		case key.Matches(keyMsg, rootKeys.Escape):
			return s, nil, backAction{target: playMenuView}
		case key.Matches(keyMsg, rootKeys.Enter):
			return s, nil, weeklyEnterAction{weekly: s.weekly}
		case keyMsg.String() == "left" || keyMsg.String() == "h":
			return s, nil, weeklyShiftAction{delta: -1, weekly: s.weekly}
		case keyMsg.String() == "right" || keyMsg.String() == "l":
			return s, nil, weeklyShiftAction{delta: 1, weekly: s.weekly}
		}
	}

	var cmd tea.Cmd
	s.weekly.table, cmd = s.weekly.table.Update(msg)
	return s, cmd, nil
}

func (s weeklyScreen) View(notice noticeState) string {
	return centerContentWithNotice(s.width, s.height, notice, weeklyViewContent(s.weekly))
}
