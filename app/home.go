package app

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/FelineStateMachine/puzzletea/config"
	"github.com/FelineStateMachine/puzzletea/daily"
	"github.com/FelineStateMachine/puzzletea/store"
	"github.com/FelineStateMachine/puzzletea/theme"
	"github.com/FelineStateMachine/puzzletea/ui"

	tea "charm.land/bubbletea/v2"
)

const (
	homeActionResume = "resume"
	homeActionDaily  = "daily"
	homeActionWeekly = "weekly"
	homeActionQuick  = "quick"
	homeActionCreate = "create"
	homeActionSaved  = "saved"
	homeActionStats  = "stats"
	homeActionGuides = "guides"
	homeActionTheme  = "theme"
	homeActionExport = "export"
	homeActionQuit   = "quit"
)

// buildHomeMenu assembles the home screen from live data: what a resume
// would open, where the daily and weekly stand, and the last create preset.
func (m model) buildHomeMenu() ui.HomeMenu {
	now := m.clockNow()
	games := m.listSavedGames()

	var play []ui.HomeItem
	if rec, ok := latestUnfinished(games); ok {
		play = append(play, ui.HomeItem{
			Action: homeActionResume, Label: "Resume", Key: "r",
			Detail: rec.Name + ", " + gameSummary(rec),
		})
	}
	play = append(play,
		ui.HomeItem{Action: homeActionDaily, Label: "Daily", Key: "d", Detail: m.dailyDetail(now)},
		ui.HomeItem{Action: homeActionWeekly, Label: "Weekly", Key: "w", Detail: m.weeklyDetail(now)},
	)
	if detail, ok := m.quickPlayDetail(); ok {
		play = append(play, ui.HomeItem{Action: homeActionQuick, Label: "Quick play", Key: "p", Detail: detail})
	}
	play = append(play,
		ui.HomeItem{Action: homeActionCreate, Label: "New puzzle", Key: "n", Detail: "choose puzzles and difficulty"},
		ui.HomeItem{Action: homeActionSaved, Label: "Saved games", Key: "s", Detail: savedDetail(games)},
	)

	more := []ui.HomeItem{
		{Action: homeActionStats, Label: "Stats", Key: "t", Detail: m.statsDetail(now)},
		{Action: homeActionGuides, Label: "Guides", Key: "g", Detail: "rules and controls"},
		{Action: homeActionTheme, Label: "Theme", Key: "h", Detail: m.themeDetail()},
		{Action: homeActionExport, Label: "Export", Key: "e", Detail: "printable puzzle packs"},
		{Action: homeActionQuit, Label: "Quit", Key: "q"},
	}

	return ui.NewHomeMenu([]ui.HomeSection{
		{Title: "Play", Items: play},
		{Title: "More", Items: more},
	})
}

func (m model) listSavedGames() []store.GameRecord {
	if m.store == nil {
		return nil
	}
	games, err := m.store.ListGames()
	if err != nil {
		log.Printf("failed to list games: %v", err)
		return nil
	}
	return games
}

func isUnfinished(rec store.GameRecord) bool {
	return rec.Status == store.StatusNew || rec.Status == store.StatusInProgress
}

// latestUnfinished returns the most recently played unfinished game. Records
// arrive newest first.
func latestUnfinished(games []store.GameRecord) (store.GameRecord, bool) {
	for _, rec := range games {
		if isUnfinished(rec) {
			return rec, true
		}
	}
	return store.GameRecord{}, false
}

func gameSummary(rec store.GameRecord) string {
	if elo := ui.FormatElo(rec); elo != "" {
		return rec.GameType + " " + elo
	}
	return rec.GameType
}

func savedDetail(games []store.GameRecord) string {
	if len(games) == 0 {
		return "none yet"
	}
	unfinished := 0
	for _, rec := range games {
		if isUnfinished(rec) {
			unfinished++
		}
	}
	return fmt.Sprintf("%d in progress, %d total", unfinished, len(games))
}

func (m model) dailyDetail(now time.Time) string {
	date := now.Format("Jan 2")
	_, gameType, _ := daily.Mode(now)
	if gameType == "" {
		return date + ", none scheduled"
	}
	status := "not started"
	if m.store != nil {
		rec, err := m.store.GetDailyGame(daily.Name(now))
		switch {
		case err != nil:
			log.Printf("failed to check daily puzzle: %v", err)
		case rec == nil:
		case rec.Status == store.StatusCompleted:
			status = "solved"
		default:
			status = "in progress"
		}
	}
	return date + ", " + gameType + ", " + status
}

func (m model) weeklyDetail(now time.Time) string {
	_, week := now.ISOWeek()
	return fmt.Sprintf("Week %d, puzzle %d of %d", week, m.currentWeeklyMenuIndex(now), weeklyEntryCount)
}

// quickPlayDetail describes what Quick play would generate: the puzzles and
// Elo last used on the New puzzle screen.
func (m model) quickPlayDetail() (string, bool) {
	if m.cfg == nil || len(m.cfg.Create.SelectedLeafIDs) == 0 {
		return "", false
	}
	leaves := newCreateState(m.cfg.Create, m.width).selectedLeaves()
	if len(leaves) == 0 {
		return "", false
	}
	var what string
	switch len(leaves) {
	case 1:
		what = leaves[0].title
	case 2:
		what = leaves[0].title + " or " + leaves[1].title
	default:
		what = fmt.Sprintf("one of %d puzzles", len(leaves))
	}
	return fmt.Sprintf("%s at Elo %d", what, createEloOrDefault(m.cfg.Create)), true
}

func createEloOrDefault(cfg config.CreateConfig) int {
	state := newCreateState(cfg, 0)
	elo, err := state.elo()
	if err != nil {
		return defaultCreateElo
	}
	return int(elo)
}

func (m model) statsDetail(now time.Time) string {
	if m.store == nil {
		return "your progress"
	}
	profile, _, err := m.loadProfile(now)
	if err != nil {
		log.Printf("failed to load profile: %v", err)
		return "your progress"
	}
	parts := []string{"level " + strconv.Itoa(profile.ProfileLevel)}
	if profile.DailyStreak > 0 {
		parts = append(parts, strconv.Itoa(profile.DailyStreak)+" day streak")
	}
	return strings.Join(parts, ", ")
}

func (m model) themeDetail() string {
	if m.cfg == nil || m.cfg.Theme == "" {
		return theme.DefaultThemeName
	}
	return m.cfg.Theme
}

// refreshHome rebuilds the home menu from current data, keeping the cursor
// on the item that was selected.
func (m model) refreshHome() model {
	selected := m.nav.home.SelectedAction()
	if screen, ok := m.screens[mainMenuView].(homeScreen); ok {
		selected = screen.menu.SelectedAction()
	}
	m.nav.home = m.buildHomeMenu()
	if selected != "" {
		m.nav.home.SelectAction(selected)
	}
	return m.initScreen(mainMenuView)
}

// showScreen switches to a menu screen. Screens that display live data are
// reloaded so they reflect whatever just happened in a game.
func (m model) showScreen(target viewState) model {
	m.state = target
	switch target {
	case mainMenuView:
		return m.refreshHome()
	case continueView:
		return m.refreshSavedGames()
	case weeklyView:
		m = m.refreshWeeklyBrowser()
		return m.initScreen(weeklyView)
	default:
		return m.resizeActiveScreen()
	}
}

// resumeLatestAction reopens the most recently played unfinished game.
type resumeLatestAction struct{}

func (a resumeLatestAction) applyToModel(m model) (model, tea.Cmd) {
	rec, ok := latestUnfinished(m.listSavedGames())
	if !ok {
		return m.setErrorf("No unfinished puzzle to resume.").refreshHome(), nil
	}
	m, _ = m.importAndActivateRecord(rec)
	return m, nil
}

// quickPlayAction generates a puzzle from the last New puzzle preset without
// opening the form.
type quickPlayAction struct{}

func (a quickPlayAction) applyToModel(m model) (model, tea.Cmd) {
	createCfg := config.CreateConfig{}
	if m.cfg != nil {
		createCfg = m.cfg.Create
	}
	m.create = newCreateState(createCfg, m.width)
	m = m.clearNotice()
	return m.generateFromCreate(mainMenuView)
}
