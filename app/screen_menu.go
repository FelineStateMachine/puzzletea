package app

import (
	"github.com/FelineStateMachine/puzzletea/ui"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// homeSignature is the author's sign-off, shown on the home panel.
const homeSignature = "- Dami"

// homeScreen is the landing screen: every destination on one level.
type homeScreen struct {
	width  int
	height int
	menu   ui.HomeMenu
}

func (s homeScreen) Resize(width, height int) screenModel {
	s.width = width
	s.height = height
	return s
}

func (s homeScreen) footer() string {
	return ui.HelpLine(0, homeKeys.ShortHelp()...)
}

func (s homeScreen) Update(msg tea.Msg) (screenModel, tea.Cmd, screenAction) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, homeKeys.Up):
			s.menu.CursorUp()
		case key.Matches(msg, homeKeys.Down):
			s.menu.CursorDown()
		case key.Matches(msg, homeKeys.Open):
			return s, nil, homeAction(s.menu.SelectedAction())
		case s.menu.SelectKey(msg.String()):
			return s, nil, homeAction(s.menu.SelectedAction())
		}
	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft {
			return s, nil, nil
		}
		layout := s.menu.Layout(s.width, s.height, homeSignature, s.footer())
		if index, ok := layout.ItemAt(msg.X, msg.Y); ok {
			s.menu.SetCursor(index)
			return s, nil, homeAction(s.menu.SelectedAction())
		}
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			s.menu.CursorUp()
		case tea.MouseWheelDown:
			s.menu.CursorDown()
		}
	}
	return s, nil, nil
}

func (s homeScreen) View(notice noticeState) string {
	below := appendNoticeContent(s.width, notice, "")
	return s.menu.View(s.width, s.height, homeSignature, s.footer(), below)
}

// homeAction maps a home item to the action that opens it.
func homeAction(action string) screenAction {
	switch action {
	case homeActionResume:
		return resumeLatestAction{}
	case homeActionDaily:
		return openDailyAction{}
	case homeActionWeekly:
		return openWeeklyAction{}
	case homeActionQuick:
		return quickPlayAction{}
	case homeActionCreate:
		return openCreateAction{}
	case homeActionSaved:
		return openContinueAction{}
	case homeActionStats:
		return openStatsAction{}
	case homeActionGuides:
		return openHelpSelectAction{}
	case homeActionTheme:
		return openThemeSelectAction{}
	case homeActionExport:
		return openExportAction{}
	case homeActionQuit:
		return quitAction{}
	default:
		return nil
	}
}
