package app

import (
	"strings"

	"github.com/FelineStateMachine/puzzletea/registry"
	"github.com/FelineStateMachine/puzzletea/store"
	"github.com/FelineStateMachine/puzzletea/theme"

	tea "charm.land/bubbletea/v2"
)

type screenAction interface {
	applyToModel(m model) (model, tea.Cmd)
}

type openStatsAction struct{}

func (a openStatsAction) applyToModel(m model) (model, tea.Cmd) {
	return m.openScreen(statsView), nil
}

type quitAction struct{}

func (a quitAction) applyToModel(m model) (model, tea.Cmd) {
	return m, tea.Quit
}

type openCreateAction struct{}

func (a openCreateAction) applyToModel(m model) (model, tea.Cmd) {
	return m.openScreen(createView), nil
}

type openContinueAction struct{}

func (a openContinueAction) applyToModel(m model) (model, tea.Cmd) {
	return m.openScreen(continueView), nil
}

type openDailyAction struct{}

func (a openDailyAction) applyToModel(m model) (model, tea.Cmd) {
	return m.handleDailyPuzzle()
}

// openExportAction returns to the export form, keeping what was filled in.
type openExportAction struct{}

func (a openExportAction) applyToModel(m model) (model, tea.Cmd) {
	return m.clearNotice().showScreen(exportView), nil
}

type openWeeklyAction struct{}

func (a openWeeklyAction) applyToModel(m model) (model, tea.Cmd) {
	return m.openScreen(weeklyView), nil
}

type backAction struct {
	target viewState
}

func (a backAction) applyToModel(m model) (model, tea.Cmd) {
	if ts, ok := m.screens[themeSelectView].(themeSelectScreen); ok && m.state == themeSelectView {
		_ = theme.Apply(ts.theme.previous)
	}
	return m.showScreen(a.target), nil
}

type continueEnterAction struct {
	record store.GameRecord
}

func (a continueEnterAction) applyToModel(m model) (model, tea.Cmd) {
	m, _ = m.importAndActivateRecordWithOptions(a.record, gameOpenOptions{returnState: continueView})
	return m, nil
}

type helpSelectEnterAction struct {
	entry registry.Entry
}

func (a helpSelectEnterAction) applyToModel(m model) (model, tea.Cmd) {
	if a.entry.Definition.Name == "" {
		return m, nil
	}
	return m.enterScreen(helpDetailView, helpDetailScreen{entry: a.entry}), nil
}

type openThemeSelectAction struct{}

func (a openThemeSelectAction) applyToModel(m model) (model, tea.Cmd) {
	return m.openScreen(themeSelectView), nil
}

type openHelpSelectAction struct{}

func (a openHelpSelectAction) applyToModel(m model) (model, tea.Cmd) {
	return m.openScreen(helpSelectView), nil
}

type exportSubmitAction struct{}

func (a exportSubmitAction) applyToModel(m model) (model, tea.Cmd) {
	return m.handleExportSubmit()
}

type screenModel interface {
	Resize(width, height int) screenModel
	Update(msg tea.Msg) (screenModel, tea.Cmd, screenAction)
	View(notice noticeState) string
}

// noticeAwareScreen is a screen whose mouse hitboxes depend on the notice
// drawn inside its panel, which shifts the centered panel.
type noticeAwareScreen interface {
	WithNotice(notice noticeState) screenModel
}

// refreshableScreen shows live data. Returning to it reloads that data while
// keeping the player's place.
type refreshableScreen interface {
	refresh(m model) (screenModel, error)
}

// screenFactory builds a screen from scratch. A screen that fails to load
// returns nil, or a usable screen alongside the error.
type screenFactory func(m model) (screenModel, error)

// screenRegistry lists every screen that can be opened without arguments.
// model.screens owns each screen's state once it is built.
var screenRegistry = map[viewState]screenFactory{
	mainMenuView: func(m model) (screenModel, error) {
		return homeScreen{menu: m.buildHomeMenu()}, nil
	},
	createView: func(m model) (screenModel, error) {
		return createScreen{create: newCreateState(m.createConfig(), m.width)}, nil
	},
	continueView: func(m model) (screenModel, error) {
		return continueScreen{cont: newContinueState(m.listSavedGames(), m.width, m.height)}, nil
	},
	weeklyView: func(m model) (screenModel, error) {
		w, err := m.loadWeekly(currentWeekCursor())
		return weeklyScreen{weekly: w}, err
	},
	helpSelectView: func(m model) (screenModel, error) {
		return newHelpSelectScreen(), nil
	},
	statsView: func(m model) (screenModel, error) {
		s, err := m.loadStats()
		if err != nil {
			return nil, err
		}
		return statsScreen{stats: s}, nil
	},
	themeSelectView: func(m model) (screenModel, error) {
		return themeSelectScreen{theme: newThemeState(m.cfg.Theme, m.width, m.height)}, nil
	},
	exportView: func(m model) (screenModel, error) {
		spec := m.initialExportSpec()
		return exportScreen{
			export: buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), m.width),
		}, nil
	},
	generatingView: func(m model) (screenModel, error) {
		return busyScreen{spinner: m.spinner, label: "Generating puzzle...", cancel: cancelSpawnAction{}}, nil
	},
	exportingView: func(m model) (screenModel, error) {
		return busyScreen{spinner: m.spinner, label: "Exporting puzzle pack...", cancel: cancelExportAction{}}, nil
	},
}

func (m model) activeScreen() screenModel {
	return m.screens[m.state]
}

// putScreen stores a screen sized to the window without switching to it.
func (m model) putScreen(state viewState, screen screenModel) model {
	if m.screens == nil {
		m.screens = make(map[viewState]screenModel)
	}
	m.screens[state] = screen.Resize(m.width, m.height)
	return m
}

// enterScreen stores a screen and switches to it.
func (m model) enterScreen(state viewState, screen screenModel) model {
	m = m.putScreen(state, screen)
	m.state = state
	return m
}

// loadScreen makes the screen for state current without switching to it: a
// missing screen is built, a live one is refreshed, and any other is resized.
func (m model) loadScreen(state viewState) model {
	screen, exists := m.screens[state]
	var err error
	switch {
	case !exists:
		factory, ok := screenRegistry[state]
		if !ok {
			return m
		}
		screen, err = factory(m)
	default:
		if live, ok := screen.(refreshableScreen); ok {
			screen, err = live.refresh(m)
		}
	}
	if err != nil {
		m = m.setErrorf("%s", capitalize(err.Error()))
	}
	if screen == nil {
		return m
	}
	return m.putScreen(state, screen)
}

// showScreen switches to a screen, keeping its state. A screen that cannot
// be loaded leaves the current one in place.
func (m model) showScreen(target viewState) model {
	m = m.loadScreen(target)
	if _, ok := m.screens[target]; ok {
		m.state = target
	}
	return m
}

// openScreen switches to a freshly built screen, dropping any earlier state.
func (m model) openScreen(target viewState) model {
	m = m.clearNotice()
	delete(m.screens, target)
	return m.showScreen(target)
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
