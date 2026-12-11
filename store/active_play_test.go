package store

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestAddActivePlayAccumulates(t *testing.T) {
	s := openTestStore(t)
	rec := newTestRecord("timed")
	if err := s.CreateGame(rec); err != nil {
		t.Fatal(err)
	}

	for _, d := range []time.Duration{1500 * time.Millisecond, 0, -time.Second, 2 * time.Second} {
		if err := s.AddActivePlay(rec.ID, d); err != nil {
			t.Fatal(err)
		}
	}

	got, err := s.GetGameByName("timed")
	if err != nil {
		t.Fatal(err)
	}
	if want := 3500 * time.Millisecond; got.ActivePlay != want {
		t.Fatalf("ActivePlay = %v, want %v", got.ActivePlay, want)
	}
}

func TestListTimedSolvesFiltersUsableRows(t *testing.T) {
	s := openTestStore(t)
	elo := 1200
	add := func(name string, status GameStatus, withElo bool, play time.Duration) {
		t.Helper()
		rec := newTestRecord(name)
		if withElo {
			rec.ActualDifficultyElo = &elo
		}
		if err := s.CreateGame(rec); err != nil {
			t.Fatal(err)
		}
		if err := s.AddActivePlay(rec.ID, play); err != nil {
			t.Fatal(err)
		}
		if err := s.UpdateStatus(rec.ID, status); err != nil {
			t.Fatal(err)
		}
	}
	add("usable", StatusCompleted, true, time.Minute)
	add("unfinished", StatusInProgress, true, time.Minute)
	add("ungraded", StatusCompleted, false, time.Minute)
	add("untimed", StatusCompleted, true, 0)

	solves, err := s.ListTimedSolves()
	if err != nil {
		t.Fatal(err)
	}
	want := []TimedSolve{{GameType: "Sudoku", Elo: 1200, ActivePlay: time.Minute}}
	if len(solves) != 1 || solves[0] != want[0] {
		t.Fatalf("ListTimedSolves() = %+v, want %+v", solves, want)
	}
}

func TestMigrationAddsActivePlayToVersion7Database(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v7.db")
	raw, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := ensureSchemaMigrationsTable(raw); err != nil {
		t.Fatal(err)
	}
	for _, m := range schemaMigrations[:7] {
		if err := m.apply(raw); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := raw.Exec(`ALTER TABLE games DROP COLUMN active_play_ms`); err != nil {
		t.Fatal(err)
	}
	if err := setSchemaVersion(raw, 7); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`INSERT INTO games (name, game_type, mode, initial_state, save_state) VALUES ('old', 'Sudoku', 'Easy', '{}', '{}')`); err != nil {
		t.Fatal(err)
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}

	s, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	rec, err := s.GetGameByName("old")
	if err != nil {
		t.Fatal(err)
	}
	if rec.ActivePlay != 0 {
		t.Fatalf("ActivePlay = %v, want 0", rec.ActivePlay)
	}
	if err := s.AddActivePlay(rec.ID, time.Second); err != nil {
		t.Fatal(err)
	}
}
