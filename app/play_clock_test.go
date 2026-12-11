package app

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/FelineStateMachine/puzzletea/store"
)

func TestPlayClockCapsIdleGapsAndPausesOnBlur(t *testing.T) {
	start := time.Date(2026, time.December, 11, 10, 0, 0, 0, time.UTC)
	c := playClock{last: start}

	c = c.observe(start.Add(30 * time.Second))
	c = c.observe(start.Add(time.Hour))
	c = c.pause(start.Add(time.Hour + 10*time.Second))
	c = c.observe(start.Add(2 * time.Hour))

	if want := 30*time.Second + idleCutoff + 10*time.Second; c.pending != want {
		t.Fatalf("pending = %v, want %v", c.pending, want)
	}
}

func TestGameViewRecordsActivePlayOnSave(t *testing.T) {
	s := openAppTestStore(t)
	rec := &store.GameRecord{Name: "timed", GameType: "Sudoku", Mode: "Easy", InitialState: "{}", SaveState: "{}", Status: store.StatusNew}
	if err := s.CreateGame(rec); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, time.December, 11, 10, 0, 0, 0, time.UTC)
	m := model{
		state: gameView,
		store: s,
		now:   func() time.Time { return now },
		session: sessionState{
			game:         &escapeTrackingGame{},
			activeGameID: rec.ID,
			clock:        playClock{last: now},
		},
	}

	step := func(advance time.Duration, msg tea.Msg) {
		now = now.Add(advance)
		next, _ := m.Update(msg)
		m = next.(model)
	}
	step(20*time.Second, tea.KeyPressMsg{Code: 'x'})
	step(5*time.Second, tea.BlurMsg{})
	step(time.Hour, tea.FocusMsg{})
	step(15*time.Second, tea.MouseClickMsg{})
	step(time.Second, tea.KeyPressMsg{Code: tea.KeyEscape})

	got, err := s.GetGameByName("timed")
	if err != nil {
		t.Fatal(err)
	}
	if want := 41 * time.Second; got.ActivePlay != want {
		t.Fatalf("ActivePlay = %v, want %v", got.ActivePlay, want)
	}
}
