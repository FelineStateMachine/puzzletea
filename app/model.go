// Package app implements the root TUI model for PuzzleTea, including
// the Elm-architecture update/view loop, game spawning, and debug overlay.
package app

import (
	"context"
	"time"

	"github.com/FelineStateMachine/puzzletea/config"
	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/registry"
	"github.com/FelineStateMachine/puzzletea/stats"
	"github.com/FelineStateMachine/puzzletea/store"
	"github.com/FelineStateMachine/puzzletea/theme"
	"github.com/FelineStateMachine/puzzletea/ui"
	"github.com/FelineStateMachine/puzzletea/weekly"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/glamour"
)

var gameCategoryItems = buildCategoryItems()

type viewState int

const (
	// mainMenuView is the home screen.
	mainMenuView viewState = iota
	createView
	exportView
	generatingView
	exportRunningView
	gameView
	continueView
	weeklyView
	helpSelectView
	helpDetailView
	statsView
	themeSelectView
)

type navigationState struct {
	home ui.HomeMenu
}

type weeklyState struct {
	table  table.Model
	rows   []weeklyRow
	cursor time.Time
}

type sessionState struct {
	game            game.Gamer
	activeGameID    int64
	completionSaved bool
	returnState     viewState
	weeklyAdvance   *weekly.Info
	generating      bool
	spawnJobID      int64
	spawnCancel     context.CancelFunc
	spawn           *spawnRequest
	clock           playClock
}

type helpState struct {
	selectList    list.Model
	category      registry.Entry
	viewport      viewport.Model
	renderer      *glamour.TermRenderer
	rendererWidth int
	rendererTheme string
	showFull      bool
}

type statsState struct {
	cards    []stats.Card
	profile  stats.ProfileBanner
	viewport viewport.Model
}

type themeState struct {
	list     list.Model
	previous string
}

type debugState struct {
	enabled  bool
	renderer *glamour.TermRenderer
	info     string
}

type spawnSource string

const (
	spawnSourceNormal spawnSource = "normal"
	spawnSourceDaily  spawnSource = "daily"
	spawnSourceWeekly spawnSource = "weekly"
)

type spawnRequest struct {
	source      spawnSource
	name        string
	gameType    string
	modeTitle   string
	run         store.RunMetadata
	returnState viewState
	exitState   viewState
	weeklyInfo  *weekly.Info
}

type model struct {
	state   viewState
	screens map[viewState]screenModel

	nav     navigationState
	cont    continueState
	session sessionState
	create  createState
	weekly  weeklyState
	help    helpState
	stats   statsState
	theme   themeState
	debug   debugState
	notice  noticeState

	spinner spinner.Model

	width  int
	height int

	store *store.Store

	cfg        *config.Config
	configPath string

	createRandIndex func(int) int
	now             func() time.Time
}

func newSpinner() spinner.Model {
	p := theme.Current()
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(p.Accent)
	return sp
}

// InitialModel creates the root TUI model for the main menu.
func InitialModel(s *store.Store, cfg *config.Config, configPath string) model {
	r := initDebugRenderer()
	m := model{
		state:      mainMenuView,
		screens:    make(map[viewState]screenModel),
		debug:      debugState{renderer: r},
		spinner:    newSpinner(),
		store:      s,
		cfg:        cfg,
		configPath: configPath,
	}
	return m.refreshHome()
}

// InitialModelWithGame creates a model that starts directly in gameView,
// bypassing the menu. Used by CLI flags (--new, --continue).
func InitialModelWithGame(s *store.Store, cfg *config.Config, configPath string, g game.Gamer, activeGameID int64, completionSaved bool) model {
	r := initDebugRenderer()
	m := model{
		state:      gameView,
		screens:    make(map[viewState]screenModel),
		debug:      debugState{renderer: r},
		spinner:    newSpinner(),
		store:      s,
		cfg:        cfg,
		configPath: configPath,
		session: sessionState{
			game:            g,
			activeGameID:    activeGameID,
			completionSaved: completionSaved,
			returnState:     mainMenuView,
			clock:           playClock{last: time.Now()},
		},
	}
	return m.refreshHome()
}

func (m model) Init() tea.Cmd {
	return nil
}
