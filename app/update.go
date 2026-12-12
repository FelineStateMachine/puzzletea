package app

import (
	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/store"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case spawnCompleteMsg:
		next, cmd := m.handleSpawnComplete(msg.jobID, msg.result)
		return next, cmd
	case game.SpawnCompleteMsg:
		next, cmd := m.handleSpawnComplete(m.session.spawnJobID, msg)
		return next, cmd
	case exportCompleteMsg:
		next, cmd := m.handleExportComplete(msg)
		return next, cmd
	case screenAction:
		// Screens whose inner models only return commands deliver their
		// actions as messages.
		return msg.applyToModel(m)
	case tea.WindowSizeMsg:
		m = m.handleWindowSize(msg)
		if m.state != gameView {
			return m, nil
		}
	}

	m = m.trackPlay(msg)
	next, cmd, handled := m.handleGlobalKey(msg)
	if handled {
		return next, cmd
	}
	m = next

	if m.state == gameView {
		gameCmd := newSessionController(&m).updateActiveGame(msg)
		return m, gameCmd
	}

	screen := m.activeScreen()
	if screen == nil {
		return m, nil
	}

	// Hand the screen the notice it is drawn with before any clear below, so
	// mouse hitboxes match what the player clicked on.
	if aware, ok := screen.(noticeAwareScreen); ok {
		screen = aware.WithNotice(m.notice)
	}

	if m.state == exportView {
		switch msg.(type) {
		case tea.KeyPressMsg, tea.MouseClickMsg:
			m = m.clearNotice()
		}
	}

	nextScreen, screenCmd, action := screen.Update(msg)
	m.screens[m.state] = nextScreen
	if action == nil {
		return m, screenCmd
	}

	next, actionCmd := m.handleScreenAction(action)
	return next, tea.Batch(screenCmd, actionCmd)
}

func (m model) handleWindowSize(msg tea.WindowSizeMsg) model {
	m.width = msg.Width
	m.height = msg.Height
	if screen := m.activeScreen(); screen != nil && m.state != gameView {
		m.screens[m.state] = screen.Resize(m.width, m.height)
	}
	return m
}

func (m model) handleGlobalKey(msg tea.Msg) (model, tea.Cmd, bool) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil, false
	}

	if m.state == gameView {
		switch {
		case key.Matches(keyMsg, rootKeys.Enter):
			next, cmd, handled := m.advanceSolvedWeekly()
			if handled {
				return next, cmd, true
			}
		case key.Matches(keyMsg, rootKeys.Escape):
			returnState := m.session.returnState
			m = saveCurrentGame(m, store.StatusInProgress)
			m = m.showScreen(returnState)
			m.debug.enabled = false
			return m, nil, true
		case key.Matches(keyMsg, rootKeys.Quit):
			m = saveCurrentGame(m, store.StatusAbandoned)
			return m, tea.Quit, true
		case key.Matches(keyMsg, rootKeys.Debug):
			m.debug.enabled = !m.debug.enabled
			if m.debug.enabled && m.session.game != nil {
				// Render now: the overlay otherwise stays blank until the next move.
				m.debug.info = m.renderDebugInfo()
			}
			return m, nil, true
		case key.Matches(keyMsg, rootKeys.FullHelp):
			m.showFullHelp = !m.showFullHelp
			if m.session.game != nil {
				m.session.game, _ = m.session.game.Update(game.HelpToggleMsg{Show: m.showFullHelp})
			}
			return m, nil, true
		case key.Matches(keyMsg, rootKeys.ResetGame):
			if m.session.game != nil {
				m.session.game = m.session.game.Reset()
			}
			return m, nil, true
		}
		return m, nil, false
	}

	switch {
	case key.Matches(keyMsg, rootKeys.Quit):
		return m, tea.Quit, true
	case key.Matches(keyMsg, rootKeys.Debug):
		m.debug.enabled = !m.debug.enabled
		return m, nil, true
	case key.Matches(keyMsg, rootKeys.FullHelp):
		m.showFullHelp = !m.showFullHelp
		return m, nil, true
	default:
		return m, nil, false
	}
}

func (m model) activeSpawnReturnState() viewState {
	if m.session.spawn == nil {
		return mainMenuView
	}
	return m.session.spawn.returnState
}

func (m model) handleScreenAction(action screenAction) (model, tea.Cmd) {
	return action.applyToModel(m)
}
