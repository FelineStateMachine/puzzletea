package app

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	sessionflow "github.com/FelineStateMachine/puzzletea/session"
	"github.com/FelineStateMachine/puzzletea/store"
	"github.com/FelineStateMachine/puzzletea/ui"
	"github.com/FelineStateMachine/puzzletea/weekly"
)

const weeklyEntryCount = 99

type weeklyRow struct {
	Index    int
	Name     string
	GameType string
	BonusXP  int
	Status   store.GameStatus
	Record   *store.GameRecord
	Playable bool
	ReadOnly bool
}

func (r weeklyRow) tableRow() table.Row {
	return table.Row{
		formatWeeklyIndex(r.Index),
		r.GameType,
		formatWeeklyBonus(r.BonusXP),
		ui.FormatStatus(r.Status),
	}
}

// currentWeekCursor is the start of the current weekly gauntlet week.
func currentWeekCursor() time.Time {
	current := weekly.Current(time.Now())
	return weekly.StartOfWeek(current.Year, current.Week, time.Local)
}

// loadWeekly builds the weekly browser for the week starting at cursor. On a
// store error it returns the browser with the rows it could build.
func (m model) loadWeekly(cursor time.Time) (weeklyState, error) {
	w := weeklyState{cursor: cursor}
	year, weekNumber := resolvedWeekCursor(cursor).ISOWeek()
	games, err := m.store.ListWeeklyGames(year, weekNumber)
	if err != nil {
		err = fmt.Errorf("could not load weekly puzzles: %w", err)
		games = nil
	}

	if isCurrentWeeklySelection(cursor) {
		w.rows = buildCurrentWeeklyRows(year, weekNumber, games)
	} else {
		w.rows = buildReviewWeeklyRows(games)
	}

	rows := make([]table.Row, 0, len(w.rows))
	for _, row := range w.rows {
		rows = append(rows, row.tableRow())
	}
	w.table = ui.InitWeeklyTable(rows, m.height)
	return w, err
}

// showWeek switches the weekly browser to the week starting at cursor.
func (m model) showWeek(cursor time.Time) model {
	w, err := m.loadWeekly(cursor)
	m = m.clearNotice().enterScreen(weeklyView, weeklyScreen{weekly: w})
	if err != nil {
		m = m.setErrorf("%s", capitalize(err.Error()))
	}
	return m
}

func isCurrentWeeklySelection(cursor time.Time) bool {
	current := weekly.Current(time.Now())
	year, weekNumber := resolvedWeekCursor(cursor).ISOWeek()
	return current.Year == year && current.Week == weekNumber
}

func weeklyPanelTitle(cursor time.Time) string {
	year, weekNumber := resolvedWeekCursor(cursor).ISOWeek()
	return "Week " + formatTwoDigits(weekNumber) + "-" + strconv.Itoa(year)
}

func resolvedWeekCursor(cursor time.Time) time.Time {
	if cursor.IsZero() {
		return currentWeekCursor()
	}
	return cursor
}

// shiftWeekCursor moves cursor by delta weeks, never past the current week.
func shiftWeekCursor(cursor time.Time, delta int) time.Time {
	next := weekly.AddWeeks(resolvedWeekCursor(cursor), delta)
	if current := currentWeekCursor(); next.After(current) {
		return current
	}
	return next
}

func (m model) openWeeklyRow(row weeklyRow) (model, tea.Cmd) {
	info, ok := weekly.ParseName(row.Name)
	if !ok {
		return m, nil
	}

	options := gameOpenOptions{
		returnState: weeklyView,
	}
	if row.Playable && !row.ReadOnly {
		infoCopy := info
		options.weeklyInfo = &infoCopy
	}

	if row.Record != nil {
		if row.ReadOnly {
			m, _ = m.importAndActivateRecordWithOptions(*row.Record, gameOpenOptions{
				readOnly:    true,
				returnState: weeklyView,
			})
			return m, nil
		}

		var resumed bool
		m, resumed = m.importAndActivateRecordWithOptions(*row.Record, options)
		if resumed {
			if err := sessionflow.ResumeAbandonedDeterministicRecord(m.store, row.Record); err != nil {
				m = m.setErrorf("%v", err)
			}
		}
		return m, nil
	}

	if !row.Playable {
		return m, nil
	}

	spawner, gameType, modeTitle := weekly.Mode(info.Year, info.Week, info.Index)
	if spawner == nil {
		return m.setErrorf("No weekly puzzle is configured for %s", row.Name), nil
	}

	rng := weekly.RNG(info.Year, info.Week, info.Index)
	infoCopy := info
	cmd := newSessionController(&m).startSeededSpawn(spawner, rng, spawnRequest{
		name:        row.Name,
		gameType:    gameType,
		modeTitle:   modeTitle,
		run:         store.WeeklyRunMetadata(info.Year, info.Week, info.Index),
		returnState: weeklyView,
		exitState:   weeklyView,
		weeklyInfo:  &infoCopy,
	})
	return m, cmd
}

func (m model) advanceSolvedWeekly() (model, tea.Cmd, bool) {
	if m.state != gameView || m.session.game == nil || !m.session.game.IsSolved() || m.session.weeklyAdvance == nil {
		return m, nil, false
	}

	info := *m.session.weeklyAdvance
	m = m.persistCompletionIfSolved()
	m = m.showWeek(weekly.StartOfWeek(info.Year, info.Week, time.Local))
	screen, _ := m.screens[weeklyView].(weeklyScreen)
	if len(screen.weekly.rows) == 0 || !screen.weekly.rows[0].Playable {
		return m, nil, true
	}

	next, cmd := m.openWeeklyRow(screen.weekly.rows[0])
	return next, cmd, true
}

func buildCurrentWeeklyRows(year, weekNumber int, games []store.GameRecord) []weeklyRow {
	byIndex := make(map[int]store.GameRecord, len(games))
	completed := make(map[int]store.GameRecord, len(games))

	for _, rec := range games {
		info, ok := weekly.ParseName(rec.Name)
		if !ok || info.Year != year || info.Week != weekNumber {
			continue
		}
		byIndex[info.Index] = rec
		if rec.Status == store.StatusCompleted {
			completed[info.Index] = rec
		}
	}

	prefix := 0
	for index := 1; index <= weeklyEntryCount; index++ {
		if _, ok := completed[index]; !ok {
			break
		}
		prefix = index
	}

	rows := make([]weeklyRow, 0, prefix+1)
	if prefix < weeklyEntryCount {
		nextIndex := prefix + 1
		if rec, ok := byIndex[nextIndex]; ok {
			recCopy := rec
			rows = append(rows, weeklyRow{
				Index:    nextIndex,
				Name:     rec.Name,
				GameType: rec.GameType,
				BonusXP:  weekly.BonusXP(nextIndex),
				Status:   rec.Status,
				Record:   &recCopy,
				Playable: true,
			})
		} else {
			_, gameType, _ := weekly.Mode(year, weekNumber, nextIndex)
			rows = append(rows, weeklyRow{
				Index:    nextIndex,
				Name:     weekly.Name(year, weekNumber, nextIndex),
				GameType: gameType,
				BonusXP:  weekly.BonusXP(nextIndex),
				Status:   store.StatusNew,
				Playable: true,
			})
		}
	}

	for index := prefix; index >= 1; index-- {
		rec := completed[index]
		recCopy := rec
		rows = append(rows, weeklyRow{
			Index:    index,
			Name:     rec.Name,
			GameType: rec.GameType,
			BonusXP:  weekly.BonusXP(index),
			Status:   rec.Status,
			Record:   &recCopy,
			ReadOnly: true,
		})
	}

	return rows
}

func buildReviewWeeklyRows(games []store.GameRecord) []weeklyRow {
	rows := make([]weeklyRow, 0, len(games))
	for _, rec := range games {
		info, ok := weekly.ParseName(rec.Name)
		if !ok || rec.Status != store.StatusCompleted {
			continue
		}

		recCopy := rec
		rows = append(rows, weeklyRow{
			Index:    info.Index,
			Name:     rec.Name,
			GameType: rec.GameType,
			BonusXP:  weekly.BonusXP(info.Index),
			Status:   rec.Status,
			Record:   &recCopy,
			ReadOnly: true,
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		return rows[i].Index > rows[j].Index
	})
	return rows
}

func formatWeeklyIndex(index int) string {
	return "#" + formatTwoDigits(index)
}

func formatWeeklyBonus(bonus int) string {
	return "+" + strconv.Itoa(bonus)
}

func formatTwoDigits(value int) string {
	if value < 10 {
		return "0" + strconv.Itoa(value)
	}
	return strconv.Itoa(value)
}
