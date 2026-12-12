package app

import (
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

func (s weeklyScreen) Update(msg tea.Msg) (screenModel, tea.Cmd, screenAction) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if ok {
		switch {
		case key.Matches(keyMsg, rootKeys.Escape):
			return s, nil, backAction{target: mainMenuView}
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
