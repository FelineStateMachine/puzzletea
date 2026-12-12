package cmd

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/FelineStateMachine/puzzletea/store"
)

func solvesOnCurve(gameType string, factor float64) []store.TimedSolve {
	var out []store.TimedSolve
	for elo := 0; elo <= 3000; elo += 500 {
		secs := factor * 30 * math.Exp2(float64(elo)/1000)
		out = append(out, store.TimedSolve{
			GameType:   gameType,
			Elo:        elo,
			ActivePlay: time.Duration(secs * float64(time.Second)),
		})
	}
	return out
}

func TestFitEloTimesFlagsHotAndColdGames(t *testing.T) {
	var solves []store.TimedSolve
	solves = append(solves, solvesOnCurve("Steady", 1)...)
	solves = append(solves, solvesOnCurve("Slow", 2)...)
	solves = append(solves, solvesOnCurve("Fast", 0.5)...)
	solves = append(solves, store.TimedSolve{GameType: "Rare", Elo: 1000, ActivePlay: time.Minute})

	report := fitEloTimes(solves)

	verdicts := map[string]string{}
	for _, g := range report.games {
		verdicts[g.gameType] = g.verdict
	}
	want := map[string]string{"Steady": "ok", "Slow": "cold", "Fast": "hot", "Rare": "few solves"}
	for game, v := range want {
		if verdicts[game] != v {
			t.Errorf("%s verdict = %q, want %q", game, verdicts[game], v)
		}
	}
	if report.games[0].gameType != "Slow" {
		t.Errorf("first row = %q, want coldest game first", report.games[0].gameType)
	}
	for _, g := range report.games {
		if g.gameType == "Steady" {
			d, ok := g.fit.eloPerDoubling()
			if !ok || math.Abs(d-1000) > 1 {
				t.Errorf("Steady Elo per doubling = %v, %v; want 1000", d, ok)
			}
		}
	}
}

func TestWriteEloReportHandlesNoData(t *testing.T) {
	var buf bytes.Buffer
	if err := writeEloReport(&buf, fitEloTimes(nil)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "No completed games") {
		t.Fatalf("output = %q", buf.String())
	}
}

func TestWriteEloReportNeedsTwoSolves(t *testing.T) {
	var buf bytes.Buffer
	solves := []store.TimedSolve{{GameType: "Sudoku", Elo: 1200, ActivePlay: 90 * time.Second}}
	if err := writeEloReport(&buf, fitEloTimes(solves)); err != nil {
		t.Fatal(err)
	}
	if out := buf.String(); !strings.Contains(out, "needs at least 2") || strings.Contains(out, "RATIO") {
		t.Fatalf("output = %q", out)
	}
}

func TestWriteEloReportListsGames(t *testing.T) {
	var buf bytes.Buffer
	if err := writeEloReport(&buf, fitEloTimes(solvesOnCurve("Sudoku", 1))); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"Pooled fit over 7 solves", "doubles every 1000 Elo", "Sudoku", "0-3000"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}
