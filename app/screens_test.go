package app

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/FelineStateMachine/puzzletea/config"
	"github.com/FelineStateMachine/puzzletea/store"
	"github.com/FelineStateMachine/puzzletea/ui"
	"github.com/charmbracelet/x/ansi"
)

func testHomeScreen() homeScreen {
	menu := ui.NewHomeMenu([]ui.HomeSection{
		{Title: "Play", Items: []ui.HomeItem{
			{Action: homeActionDaily, Label: "Today", Key: "d"},
			{Action: homeActionCreate, Label: "Fresh one", Key: "n"},
		}},
		{Title: "More", Items: []ui.HomeItem{
			{Action: homeActionExport, Label: "Print Pack", Key: "e"},
			{Action: homeActionGuides, Label: "Help Docs", Key: "g"},
		}},
	})
	return homeScreen{width: 80, height: 24, menu: menu}
}

func TestHomeScreenRoutesByStableAction(t *testing.T) {
	tests := []struct {
		name string
		keys []tea.KeyPressMsg
		want screenAction
	}{
		{
			name: "enter opens the selected item",
			keys: []tea.KeyPressMsg{{Code: tea.KeyEnter}},
			want: openDailyAction{},
		},
		{
			name: "arrows move before enter",
			keys: []tea.KeyPressMsg{{Code: tea.KeyDown}, {Code: tea.KeyEnter}},
			want: openCreateAction{},
		},
		{
			name: "up wraps to the last item",
			keys: []tea.KeyPressMsg{{Code: tea.KeyUp}, {Code: tea.KeyEnter}},
			want: openHelpSelectAction{},
		},
		{
			name: "shortcut letter opens directly",
			keys: []tea.KeyPressMsg{{Code: 'e', Text: "e"}},
			want: openExportAction{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var screen screenModel = testHomeScreen()
			var action screenAction
			for _, msg := range tt.keys {
				screen, _, action = screen.Update(msg)
			}
			if action != tt.want {
				t.Fatalf("action = %T, want %T", action, tt.want)
			}
		})
	}
}

func TestHomeScreenIgnoresUnknownLetter(t *testing.T) {
	_, _, action := testHomeScreen().Update(tea.KeyPressMsg{Code: 'z', Text: "z"})
	if action != nil {
		t.Fatalf("action = %T, want nil", action)
	}
}

func TestHomeScreenClickOpensTheItemUnderThePointer(t *testing.T) {
	screen := testHomeScreen()
	view := screen.View(noticeState{})

	row, col := -1, -1
	for y, line := range strings.Split(ansi.Strip(view), "\n") {
		if x := strings.Index(line, "Print Pack"); x >= 0 {
			row, col = y, lipgloss.Width(line[:x])
		}
	}
	if row < 0 {
		t.Fatalf("home view does not show the item:\n%s", view)
	}

	_, _, action := screen.Update(tea.MouseClickMsg{X: col + 1, Y: row, Button: tea.MouseLeft})
	if _, ok := action.(openExportAction); !ok {
		t.Fatalf("click action = %T, want %T", action, openExportAction{})
	}

	_, _, action = screen.Update(tea.MouseClickMsg{X: col + 1, Y: 0, Button: tea.MouseLeft})
	if action != nil {
		t.Fatalf("click outside the items gave %T, want nil", action)
	}
}

func TestHomeNoticeDoesNotMoveItems(t *testing.T) {
	screen := testHomeScreen()
	plain := strings.Split(screen.View(noticeState{}), "\n")
	noticed := strings.Split(screen.View(noticeState{level: noticeLevelError, message: "boom"}), "\n")

	for y, line := range plain {
		if strings.Contains(line, "Print Pack") && !strings.Contains(noticed[y], "Print Pack") {
			t.Fatalf("notice moved the item off row %d", y)
		}
	}
}

func TestBuildHomeMenuReflectsSavedState(t *testing.T) {
	s := openAppTestStore(t)
	m := model{store: s, cfg: config.Default(), width: 100, height: 30}

	if got := m.buildHomeMenu().SelectedAction(); got != homeActionDaily {
		t.Fatalf("first item with no saves = %q, want %q", got, homeActionDaily)
	}

	elo := 1500
	if err := s.CreateGame(&store.GameRecord{
		Name:                "shadow-trail",
		GameType:            "Sudoku",
		Mode:                "Sudoku",
		Status:              store.StatusInProgress,
		RunKind:             store.RunKindNormal,
		ActualDifficultyElo: &elo,
	}); err != nil {
		t.Fatal(err)
	}

	menu := m.buildHomeMenu()
	item, ok := menu.Selected()
	if !ok || item.Action != homeActionResume {
		t.Fatalf("first item with an unfinished save = %+v, want resume", item)
	}
	if want := "shadow-trail, Sudoku 1500"; item.Detail != want {
		t.Fatalf("resume detail = %q, want %q", item.Detail, want)
	}
	if menu.SelectAction(homeActionQuick) {
		t.Fatal("quick play should be hidden until a create preset is saved")
	}
}

func TestRefreshHomeKeepsSelection(t *testing.T) {
	m := model{store: openAppTestStore(t), cfg: config.Default(), width: 100, height: 30}
	m = m.loadScreen(mainMenuView)

	screen := m.screens[mainMenuView].(homeScreen)
	screen.menu.SelectAction(homeActionStats)
	m.screens[mainMenuView] = screen

	m = m.loadScreen(mainMenuView)
	if got := m.screens[mainMenuView].(homeScreen).menu.SelectedAction(); got != homeActionStats {
		t.Fatalf("selection after refresh = %q, want %q", got, homeActionStats)
	}
}

func savedTestRecords() []store.GameRecord {
	now := time.Now()
	elo := 2100
	return []store.GameRecord{
		{ID: 1, Name: "amber-fox", GameType: "Takuzu", Status: store.StatusInProgress, UpdatedAt: now, ActualDifficultyElo: &elo},
		{ID: 2, Name: "quiet-reef", GameType: "Sudoku", Status: store.StatusCompleted, UpdatedAt: now},
		{ID: 3, Name: "lone-pine", GameType: "Sudoku", Status: store.StatusNew, UpdatedAt: now},
	}
}

func TestSavedGamesListsEveryRowOfAShortList(t *testing.T) {
	state := newContinueState(savedTestRecords()[:1], 120, 40)

	if got := state.table.Height(); got != 1 {
		t.Fatalf("visible rows = %d, want 1", got)
	}
	if view := state.table.View(); !strings.Contains(view, "amber-fox") {
		t.Fatalf("table does not show its only row:\n%s", view)
	}
}

func TestSavedGamesTabsAndFilter(t *testing.T) {
	var screen screenModel = continueScreen{width: 120, height: 40, cont: newContinueState(savedTestRecords(), 120, 40)}
	names := func() string {
		var out []string
		for _, rec := range screen.(continueScreen).cont.games {
			out = append(out, rec.Name)
		}
		return strings.Join(out, ",")
	}
	press := func(msgs ...tea.KeyPressMsg) {
		for _, msg := range msgs {
			screen, _, _ = screen.Update(msg)
		}
	}

	if got, want := names(), "amber-fox,lone-pine"; got != want {
		t.Fatalf("default tab lists %q, want unfinished games %q", got, want)
	}

	press(tea.KeyPressMsg{Code: tea.KeyTab})
	if got, want := names(), "quiet-reef"; got != want {
		t.Fatalf("completed tab lists %q, want %q", got, want)
	}

	press(tea.KeyPressMsg{Code: tea.KeyTab})
	if got, want := names(), "amber-fox,quiet-reef,lone-pine"; got != want {
		t.Fatalf("all tab lists %q, want %q", got, want)
	}

	press(tea.KeyPressMsg{Code: '/', Text: "/"})
	for _, r := range "sudoku" {
		press(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	if got, want := names(), "quiet-reef,lone-pine"; got != want {
		t.Fatalf("filter lists %q, want %q", got, want)
	}

	press(tea.KeyPressMsg{Code: tea.KeyEnter})
	if screen.(continueScreen).cont.filtering {
		t.Fatal("enter should leave filter entry")
	}
	if got, want := names(), "quiet-reef,lone-pine"; got != want {
		t.Fatalf("filter after enter lists %q, want %q", got, want)
	}

	var action screenAction
	screen, _, action = screen.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if action != nil {
		t.Fatalf("first escape gave %T, want it to clear the filter", action)
	}
	if got, want := names(), "amber-fox,quiet-reef,lone-pine"; got != want {
		t.Fatalf("cleared filter lists %q, want %q", got, want)
	}

	_, _, action = screen.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if back, ok := action.(backAction); !ok || back.target != mainMenuView {
		t.Fatalf("second escape gave %#v, want back to home", action)
	}
}

func TestSavedGamesAbandonNeedsConfirmation(t *testing.T) {
	var screen screenModel = continueScreen{width: 120, height: 40, cont: newContinueState(savedTestRecords(), 120, 40)}
	x := tea.KeyPressMsg{Code: 'x', Text: "x"}

	screen, _, action := screen.Update(x)
	if action != nil {
		t.Fatalf("first x gave %T, want a confirmation prompt", action)
	}
	screen, _, action = screen.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if action != nil || screen.(continueScreen).cont.pendingAbandon != 0 {
		t.Fatal("another key should cancel the pending abandon")
	}

	screen, _, _ = screen.Update(x)
	_, _, action = screen.Update(x)
	if got, ok := action.(abandonSavedGameAction); !ok || got.id != 1 {
		t.Fatalf("second x gave %#v, want abandon of game 1", action)
	}
}

func TestSavedGamesWillNotAbandonCompletedGames(t *testing.T) {
	state := newContinueState(savedTestRecords(), 120, 40)
	state.tab = savedTabCompleted
	var screen screenModel = continueScreen{width: 120, height: 40, cont: state.rebuilt(120, 40)}

	screen, _, _ = screen.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if screen.(continueScreen).cont.pendingAbandon != 0 {
		t.Fatal("completed games must not be offered for abandon")
	}
}

func TestSavedTableLayoutDropsColumnsAsWidthShrinks(t *testing.T) {
	counts := map[int]int{104: 5, 60: 4, 50: 3, 40: 2, 20: 2}
	for width, want := range counts {
		layout := ui.NewSavedTableLayout(width)
		if got := len(layout.Columns()); got != want {
			t.Errorf("width %d: %d columns, want %d", width, got, want)
		}
		if width >= 30 && layout.Width() > width {
			t.Errorf("width %d: table is %d wide", width, layout.Width())
		}
	}
}

func TestEscapeFromGameReturnsToSavedGames(t *testing.T) {
	s := openAppTestStore(t)
	m := model{state: continueView, width: 120, height: 40, store: s, cfg: config.Default()}
	m, _ = openContinueAction{}.applyToModel(m)
	m.session.returnState = continueView
	m.state = gameView

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if got := next.(model).state; got != continueView {
		t.Fatalf("state after escape = %d, want %d (continueView)", got, continueView)
	}
}
