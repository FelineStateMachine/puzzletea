package ui

import (
	"fmt"
	"strconv"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
	"github.com/FelineStateMachine/puzzletea/store"
	"github.com/FelineStateMachine/puzzletea/theme"
)

// MaxTableRows is the most rows a table shows at once.
const MaxTableRows = 20

// tableHeaderHeight is the header row plus its bottom border. The bubbles
// table counts it as part of the height passed to SetHeight.
const tableHeaderHeight = 2

const (
	savedTableMaxWidth  = 104
	savedNameMinWidth   = 16
	savedNameMaxWidth   = 36
	savedGameWidth      = 14
	savedEloWidth       = 5
	savedStatusWidth    = 11
	savedUpdatedWidth   = 12
	tableCellPadding    = 2
	savedNarrowestWidth = 8
	weeklyTableWidth    = 53
)

// WeeklyTableWidth is the natural width of the weekly browser table.
func WeeklyTableWidth() int {
	return weeklyTableWidth
}

// TableHeight is the SetHeight value that shows exactly rows data rows.
func TableHeight(rows int) int {
	return rows + tableHeaderHeight
}

// FormatStatus converts a GameStatus enum to a human-readable display string.
func FormatStatus(s store.GameStatus) string {
	switch s {
	case store.StatusNew:
		return "New"
	case store.StatusInProgress:
		return "In Progress"
	case store.StatusCompleted:
		return "Completed"
	default:
		return string(s)
	}
}

// FormatElo returns a game's measured Elo, falling back to its target, or ""
// when it has neither.
func FormatElo(g store.GameRecord) string {
	switch {
	case g.ActualDifficultyElo != nil:
		return strconv.Itoa(*g.ActualDifficultyElo)
	case g.TargetDifficultyElo != nil:
		return strconv.Itoa(*g.TargetDifficultyElo)
	default:
		return ""
	}
}

// SavedTableLayout decides which saved-game columns fit a given width. The
// name always shows; the others drop away, least useful first, as the
// terminal narrows.
type SavedTableLayout struct {
	nameWidth   int
	showElo     bool
	showStatus  bool
	showUpdated bool
}

// NewSavedTableLayout fits the saved-games columns into width cells.
func NewSavedTableLayout(width int) SavedTableLayout {
	width = min(width, savedTableMaxWidth)
	layout := SavedTableLayout{showElo: true, showStatus: true, showUpdated: true}
	if width-layout.fixedWidth() < savedNameMinWidth {
		layout.showUpdated = false
	}
	if width-layout.fixedWidth() < savedNameMinWidth {
		layout.showElo = false
	}
	if width-layout.fixedWidth() < savedNameMinWidth {
		layout.showStatus = false
	}
	layout.nameWidth = min(max(width-layout.fixedWidth(), savedNarrowestWidth), savedNameMaxWidth)
	return layout
}

// fixedWidth is the space taken by everything except the name text.
func (l SavedTableLayout) fixedWidth() int {
	width := savedGameWidth + 2*tableCellPadding
	if l.showElo {
		width += savedEloWidth + tableCellPadding
	}
	if l.showStatus {
		width += savedStatusWidth + tableCellPadding
	}
	if l.showUpdated {
		width += savedUpdatedWidth + tableCellPadding
	}
	return width
}

// Width is the table's total rendered width.
func (l SavedTableLayout) Width() int {
	return l.nameWidth + l.fixedWidth()
}

// Columns returns the table columns for this layout.
func (l SavedTableLayout) Columns() []table.Column {
	columns := []table.Column{
		{Title: "Name", Width: l.nameWidth},
		{Title: "Game", Width: savedGameWidth},
	}
	if l.showElo {
		columns = append(columns, table.Column{Title: "Elo", Width: savedEloWidth})
	}
	if l.showStatus {
		columns = append(columns, table.Column{Title: "Status", Width: savedStatusWidth})
	}
	if l.showUpdated {
		columns = append(columns, table.Column{Title: "Last Played", Width: savedUpdatedWidth})
	}
	return columns
}

// Row renders one saved game for this layout.
func (l SavedTableLayout) Row(g store.GameRecord) table.Row {
	row := table.Row{g.Name, g.GameType}
	if l.showElo {
		elo := FormatElo(g)
		if elo == "" {
			elo = "—"
		}
		row = append(row, elo)
	}
	if l.showStatus {
		row = append(row, FormatStatus(g.Status))
	}
	if l.showUpdated {
		row = append(row, g.UpdatedAt.Local().Format("Jan 02 15:04"))
	}
	return row
}

// NewSavedTable builds the saved-games table for the given layout, showing
// at most visibleRows rows at once.
func NewSavedTable(layout SavedTableLayout, games []store.GameRecord, visibleRows int) table.Model {
	rows := make([]table.Row, len(games))
	for i, g := range games {
		rows[i] = layout.Row(g)
	}
	t := table.New(
		table.WithColumns(layout.Columns()),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithWidth(layout.Width()),
	)
	t.SetStyles(defaultTableStyles())
	t.SetHeight(TableHeight(min(len(rows), visibleRows)))
	return t
}

// InitWeeklyTable builds the weekly browser table from pre-rendered rows.
func InitWeeklyTable(rows []table.Row, height int) table.Model {
	columns := []table.Column{
		{Title: "Puzzle", Width: 8},
		{Title: "Game", Width: 15},
		{Title: "Bonus XP", Width: 10},
		{Title: "Status", Width: 12},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithWidth(weeklyTableWidth),
	)
	t.SetStyles(defaultTableStyles())
	t.SetHeight(TableHeight(WeeklyVisibleRows(height)))
	return t
}

func defaultTableStyles() table.Styles {
	p := theme.Current()

	st := table.DefaultStyles()
	st.Header = st.Header.
		Bold(true).
		Foreground(p.Accent).
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		BorderForeground(p.Border)
	st.Selected = st.Selected.
		Foreground(p.AccentText).
		Background(p.Accent).
		Bold(true)
	st.Cell = st.Cell.
		Foreground(p.FG)
	return st
}

// WeeklyVisibleRows is how many weekly rows a terminal of the given height
// shows. It does not depend on the row count, so the weekly panel keeps one
// size as the gauntlet fills in.
func WeeklyVisibleRows(height int) int {
	const chrome = 14 // panel frame, title, table header, footer
	return max(min(MaxTableRows, height-chrome), 1)
}

// TablePagination returns a position string like "1–20 of 45", or an empty
// string when every row is visible.
func TablePagination(t table.Model) string {
	total := len(t.Rows())
	height := t.Height()
	if height <= 0 || total <= height {
		return ""
	}
	cursor := t.Cursor()

	start := cursor - height + 1
	start = max(start, 0)
	end := start + height
	if end > total {
		end = total
		start = end - height
	}

	return FooterHint().Render(fmt.Sprintf("%d–%d of %d", start+1, end, total))
}
