package app

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/FelineStateMachine/puzzletea/config"
	"github.com/FelineStateMachine/puzzletea/export/pack"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

func TestHandleExportEnterLoadsPersistedDefaults(t *testing.T) {
	tmp := t.TempDir()
	t.Chdir(tmp)

	m := model{
		cfg: &config.Config{
			Export: config.ExportConfig{
				Title:         "Saved Sampler",
				Volume:        3,
				SheetLayout:   "duplex-booklet",
				PDFOutputPath: filepath.Join(tmp, "saved.pdf"),
				Counts: map[puzzle.GameID]map[puzzle.ModeID]int{
					puzzle.CanonicalGameID("Sudoku"): {
						puzzle.CanonicalModeID("Sudoku"): 4,
					},
				},
			},
		},
		width:  100,
		height: 30,
	}

	got, _ := openExportAction{}.applyToModel(m)

	es, ok := got.screens[exportView].(exportScreen)
	if !ok {
		t.Fatal("expected export screen to be initialized")
	}
	if got.state != exportView {
		t.Fatalf("state = %d, want %d", got.state, exportView)
	}
	if es.export.values.Title != "Saved Sampler" {
		t.Fatalf("title = %q, want %q", es.export.values.Title, "Saved Sampler")
	}
	if es.export.values.Volume != "3" {
		t.Fatalf("volume = %q, want %q", es.export.values.Volume, "3")
	}
	if es.export.cards[findExportCardIndex(es.export.cards, puzzle.CanonicalGameID("Sudoku"))].Count != 4 {
		t.Fatal("expected persisted count to populate the form")
	}
}

func TestHandleExportCompleteSuccessShowsSuccessNotice(t *testing.T) {
	tmp := t.TempDir()
	t.Chdir(tmp)

	m := model{
		state:  exportingView,
		width:  100,
		height: 30,
		screens: map[viewState]screenModel{
			exportView: exportScreen{
				jobID:  7,
				export: buildInitialExportState(exportValuesFromSpec(packexport.DefaultSpec(tmp)), buildExportCardsFromSpec(packexport.DefaultSpec(tmp)), 100),
			},
		},
	}

	got, _ := m.handleExportComplete(exportCompleteMsg{
		jobID: 7,
		result: packexport.Result{
			TotalCount:    10,
			PDFOutputPath: filepath.Join(tmp, "sample.pdf"),
		},
	})

	if got.state != exportView {
		t.Fatalf("state = %d, want %d", got.state, exportView)
	}
	if got.notice.level != noticeLevelSuccess {
		t.Fatalf("notice level = %q, want %q", got.notice.level, noticeLevelSuccess)
	}
	if got.notice.message == "" {
		t.Fatal("expected success notice")
	}
	if strings.Contains(got.notice.message, ".jsonl") {
		t.Fatalf("notice message = %q, did not expect jsonl path when jsonl export is disabled", got.notice.message)
	}
}

func TestHandleExportCompleteSuccessIncludesJSONLWhenPresent(t *testing.T) {
	tmp := t.TempDir()
	t.Chdir(tmp)

	jsonlPath := filepath.Join(tmp, "sample.jsonl")
	m := model{
		state:  exportingView,
		width:  100,
		height: 30,
		screens: map[viewState]screenModel{
			exportView: exportScreen{
				jobID:  8,
				export: buildInitialExportState(exportValuesFromSpec(packexport.DefaultSpec(tmp)), buildExportCardsFromSpec(packexport.DefaultSpec(tmp)), 100),
			},
		},
	}

	got, _ := m.handleExportComplete(exportCompleteMsg{
		jobID: 8,
		result: packexport.Result{
			TotalCount:      10,
			PDFOutputPath:   filepath.Join(tmp, "sample.pdf"),
			JSONLOutputPath: jsonlPath,
		},
	})

	if !strings.Contains(got.notice.message, jsonlPath) {
		t.Fatalf("notice message = %q, want jsonl output path", got.notice.message)
	}
}

func TestHandleExportCompleteFailureShowsErrorNotice(t *testing.T) {
	tmp := t.TempDir()
	t.Chdir(tmp)

	m := model{
		state:  exportingView,
		width:  100,
		height: 30,
		screens: map[viewState]screenModel{
			exportView: exportScreen{
				jobID:  9,
				export: buildInitialExportState(exportValuesFromSpec(packexport.DefaultSpec(tmp)), buildExportCardsFromSpec(packexport.DefaultSpec(tmp)), 100),
			},
		},
	}

	got, _ := m.handleExportComplete(exportCompleteMsg{
		jobID: 9,
		err:   assertiveError("boom"),
	})

	if got.notice.level != noticeLevelError {
		t.Fatalf("notice level = %q, want %q", got.notice.level, noticeLevelError)
	}
	if got.state != exportView {
		t.Fatalf("state = %d, want %d", got.state, exportView)
	}
}

func TestHandleExportSubmitRejectsInvalidVolumeInput(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 160)
	state.volumeInput.SetValue("abc")

	m := model{
		state:  exportView,
		width:  100,
		height: 30,
		screens: map[viewState]screenModel{
			exportView: exportScreen{export: state, width: 100, height: 30},
		},
	}

	got, _ := m.handleExportSubmit()

	if got.state != exportView {
		t.Fatalf("state = %d, want %d", got.state, exportView)
	}
	if got.notice.level != noticeLevelError {
		t.Fatalf("notice level = %q, want %q", got.notice.level, noticeLevelError)
	}
	if !strings.Contains(got.notice.message, "volume") {
		t.Fatalf("notice message = %q, want volume validation error", got.notice.message)
	}
}

func TestExportCardLayoutTargetsDenseDesktop(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 190)

	if got := state.cardColumns(190); got != 5 {
		t.Fatalf("cardColumns(190) = %d, want 5", got)
	}
	if got := state.visibleCardRows(190, 34); got < 3 {
		t.Fatalf("visibleCardRows(190, 34) = %d, want at least 3", got)
	}
}

func TestRenderCardShowsSelectedCount(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 190)
	state.focus = exportFocusCards
	state.cardIndex = findExportCardIndex(state.cards, puzzle.CanonicalGameID("Sudoku"))

	rendered := state.renderCard(state.cardIndex, exportCardWidth(190, state.cardColumns(190)))

	if !strings.Contains(rendered, "▸") || !strings.Contains(rendered, "◂") {
		t.Fatal("expected cursor markers around the selected count")
	}
	if !strings.Contains(rendered, "2") {
		t.Fatal("expected the Sudoku count in card")
	}
	for _, name := range []string{"Easy", "Medium", "Hard"} {
		if strings.Contains(rendered, name) {
			t.Fatalf("card still shows retired difficulty name %q", name)
		}
	}
}

func TestExportCardArrowNavigationMovesAcrossGames(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 190)
	state.focus = exportFocusCards
	state.cardIndex = 0

	if handled := state.handleNavigationKey(tea.KeyPressMsg{Code: tea.KeyRight}, 190, 30); !handled {
		t.Fatal("expected right arrow to be handled")
	}
	if state.cardIndex != 1 {
		t.Fatalf("cardIndex = %d, want 1", state.cardIndex)
	}

	if handled := state.handleNavigationKey(tea.KeyPressMsg{Code: tea.KeyLeft}, 190, 30); !handled {
		t.Fatal("expected left arrow to be handled")
	}
	if handled := state.handleNavigationKey(tea.KeyPressMsg{Code: tea.KeyLeft}, 190, 30); !handled {
		t.Fatal("expected left arrow to be handled")
	}
	if state.cardIndex != 0 {
		t.Fatalf("cardIndex = %d, want 0", state.cardIndex)
	}
}

func TestExportCardDigitsEditSelectedCount(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 190)
	state.focus = exportFocusCards
	state.cardIndex = findExportCardIndex(state.cards, puzzle.CanonicalGameID("Nurikabe"))

	state.cards[state.cardIndex].Count = 0
	if handled := state.handleNavigationKey(tea.KeyPressMsg{Code: '4', Text: "4"}, 190, 30); !handled {
		t.Fatal("expected digit key to be handled")
	}
	if got := state.cards[state.cardIndex].Count; got != 4 {
		t.Fatalf("count = %d, want 4", got)
	}

	if handled := state.handleNavigationKey(tea.KeyPressMsg{Code: tea.KeyBackspace}, 190, 30); !handled {
		t.Fatal("expected backspace to be handled")
	}
	if got := state.cards[state.cardIndex].Count; got != 0 {
		t.Fatalf("count after backspace = %d, want 0", got)
	}
}

func TestRenderSummaryIncludesSelectedValue(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 190)
	state.focus = exportFocusCards
	state.cardIndex = findExportCardIndex(state.cards, puzzle.CanonicalGameID("Sudoku"))

	rendered := state.renderSummary(190)
	if !strings.Contains(rendered, "Sudoku = 2") {
		t.Fatal("expected summary to include selected game and value")
	}
}

func TestExportMouseClickOnSummaryButtonSubmits(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 190)

	screenWidth, screenHeight := 220, 40
	contentWidth, contentHeight := exportContentBounds(screenWidth, screenHeight)
	metrics := state.contentMetrics(contentWidth, contentHeight)
	buttonWidth := lipgloss.Width(renderChoiceChip("Export", false))
	_, _, contentX, contentY := exportPanelContentOrigin(screenWidth, screenHeight, state.view(contentWidth, contentHeight))

	click := tea.MouseClickMsg{
		X: contentX + metrics.Width - buttonWidth + 1,
		Y: contentY + metrics.SettingsHeight,
	}
	cmd, handled := state.handleMouseClick(click, screenWidth, screenHeight, contentWidth, contentHeight)
	if !handled {
		t.Fatal("expected export button click to be handled")
	}
	if state.focus != exportFocusSubmit {
		t.Fatalf("focus = %v, want exportFocusSubmit after submit button click", state.focus)
	}
	if cmd == nil {
		t.Fatal("expected submit button click to return a non-nil command")
	}
}

func TestExportMouseClickFocusesTextFields(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	spec.Seed = "sample-seed"
	spec.JSONLOutputPath = filepath.Join(tmp, "out", "sample.jsonl")
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 220)

	screenWidth, screenHeight := 220, 40
	contentWidth, contentHeight := exportContentBounds(screenWidth, screenHeight)
	metrics := state.contentMetrics(contentWidth, contentHeight)
	_, _, contentX, contentY := exportPanelContentOrigin(screenWidth, screenHeight, state.view(contentWidth, contentHeight))

	tests := []struct {
		name     string
		rect     exportRect
		focus    exportFocus
		position func() int
	}{
		{"title", metrics.Settings.Title, exportFocusTitle, func() int { return state.titleInput.Position() }},
		{"advert", metrics.Settings.Advert, exportFocusAdvert, func() int { return state.advertInput.Position() }},
		{"seed", metrics.Settings.Seed, exportFocusSeed, func() int { return state.seedInput.Position() }},
		{"pdf", metrics.Settings.PDFPath, exportFocusPDFPath, func() int { return state.pdfPathInput.Position() }},
		{"jsonl path", metrics.Settings.JSONLPath, exportFocusJSONLPath, func() int { return state.jsonlPathInput.Position() }},
	}

	for _, tt := range tests {
		click := tea.MouseClickMsg{
			X: contentX + tt.rect.X + min(tt.rect.W-2, 14),
			Y: contentY + tt.rect.Y + 1,
		}
		_, handled := state.handleMouseClick(click, screenWidth, screenHeight, contentWidth, contentHeight)
		if !handled {
			t.Fatalf("%s click was not handled", tt.name)
		}
		if state.focus != tt.focus {
			t.Fatalf("%s focus = %v, want %v", tt.name, state.focus, tt.focus)
		}
		if got := tt.position(); got <= 0 {
			t.Fatalf("%s cursor position = %d, want > 0", tt.name, got)
		}
	}
}

func TestExportMouseClickFocusesHeaderTextarea(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	spec.Header = "line one\nline two\nline three"
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 220)

	screenWidth, screenHeight := 220, 40
	contentWidth, contentHeight := exportContentBounds(screenWidth, screenHeight)
	metrics := state.contentMetrics(contentWidth, contentHeight)
	_, _, contentX, contentY := exportPanelContentOrigin(screenWidth, screenHeight, state.view(contentWidth, contentHeight))

	click := tea.MouseClickMsg{
		X: contentX + metrics.Settings.Header.X + 18,
		Y: contentY + metrics.Settings.Header.Y + 4,
	}
	_, handled := state.handleMouseClick(click, screenWidth, screenHeight, contentWidth, contentHeight)
	if !handled {
		t.Fatal("expected header click to be handled")
	}
	if state.focus != exportFocusHeader {
		t.Fatalf("focus = %v, want exportFocusHeader", state.focus)
	}
	if got := state.headerInput.Line(); got != 2 {
		t.Fatalf("header line = %d, want 2", got)
	}
	if got := state.headerInput.LineInfo().CharOffset; got <= 0 {
		t.Fatalf("header char offset = %d, want > 0", got)
	}
}

func TestExportMouseClickTogglesJSONLImmediately(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 220)

	screenWidth, screenHeight := 220, 40
	contentWidth, contentHeight := exportContentBounds(screenWidth, screenHeight)
	metrics := state.contentMetrics(contentWidth, contentHeight)
	_, _, contentX, contentY := exportPanelContentOrigin(screenWidth, screenHeight, state.view(contentWidth, contentHeight))

	click := tea.MouseClickMsg{
		X: contentX + metrics.Settings.JSONL.X + 4,
		Y: contentY + metrics.Settings.JSONL.Y + 1,
	}
	_, handled := state.handleMouseClick(click, screenWidth, screenHeight, contentWidth, contentHeight)
	if !handled {
		t.Fatal("expected JSONL click to be handled")
	}
	if !state.values.JSONLEnabled {
		t.Fatal("expected JSONL click to toggle enabled")
	}
	if state.focus != exportFocusJSONLToggle {
		t.Fatalf("focus = %v, want exportFocusJSONLToggle", state.focus)
	}
}

func TestExportMouseClickCyclesLayoutImmediately(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 220)

	screenWidth, screenHeight := 220, 40
	contentWidth, contentHeight := exportContentBounds(screenWidth, screenHeight)
	metrics := state.contentMetrics(contentWidth, contentHeight)
	_, _, contentX, contentY := exportPanelContentOrigin(screenWidth, screenHeight, state.view(contentWidth, contentHeight))

	click := tea.MouseClickMsg{
		X: contentX + metrics.Settings.Layout.X + 5,
		Y: contentY + metrics.Settings.Layout.Y + 1,
	}
	_, handled := state.handleMouseClick(click, screenWidth, screenHeight, contentWidth, contentHeight)
	if !handled {
		t.Fatal("expected layout click to be handled")
	}
	if state.values.SheetLayout != "duplex-booklet" {
		t.Fatalf("layout = %q, want %q", state.values.SheetLayout, "duplex-booklet")
	}
}

func TestExportMouseClickSelectsCardWithoutChangingCount(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 220)

	screenWidth, screenHeight := 220, 40
	contentWidth, contentHeight := exportContentBounds(screenWidth, screenHeight)
	metrics := state.contentMetrics(contentWidth, contentHeight)
	_, _, contentX, contentY := exportPanelContentOrigin(screenWidth, screenHeight, state.view(contentWidth, contentHeight))

	target := metrics.CardRects[1]
	before := state.cards[target.Index].Count
	// The count chip sits two cells in from the card's top-left corner.
	click := tea.MouseClickMsg{
		X: contentX + target.Rect.X + 3,
		Y: contentY + target.Rect.Y + 2,
	}
	_, handled := state.handleMouseClick(click, screenWidth, screenHeight, contentWidth, contentHeight)
	if !handled {
		t.Fatal("expected card click to be handled")
	}
	if state.cardIndex != target.Index {
		t.Fatalf("cardIndex = %d, want %d", state.cardIndex, target.Index)
	}
	if got := state.cards[target.Index].Count; got != before {
		t.Fatalf("count changed on click: got %d want %d", got, before)
	}
}

func TestExportMouseWheelScrollsCardRows(t *testing.T) {
	tmp := t.TempDir()
	spec := packexport.DefaultSpec(tmp)
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 220)

	screenWidth, screenHeight := 220, 30
	contentWidth, contentHeight := exportContentBounds(screenWidth, screenHeight)
	metrics := state.contentMetrics(contentWidth, contentHeight)
	_, _, contentX, contentY := exportPanelContentOrigin(screenWidth, screenHeight, state.view(contentWidth, contentHeight))

	if max((len(state.cards)+metrics.CardColumns-1)/metrics.CardColumns, 1) <= metrics.VisibleRows {
		t.Fatal("test setup expected scrollable card grid")
	}

	wheel := tea.MouseWheelMsg{
		X:      contentX + metrics.CardsRect.X + 2,
		Y:      contentY + metrics.CardsRect.Y + 1,
		Button: tea.MouseWheelDown,
	}
	if handled := state.handleMouseWheel(wheel, screenWidth, screenHeight, contentWidth, contentHeight); !handled {
		t.Fatal("expected wheel event to be handled")
	}
	if state.cardRowOffset <= 0 {
		t.Fatalf("cardRowOffset = %d, want > 0", state.cardRowOffset)
	}
}

func findExportCardIndex(cards []exportGameCard, gameID puzzle.GameID) int {
	for i, card := range cards {
		if card.GameID == gameID {
			return i
		}
	}
	return 0
}

func TestExportPageDownKeepsScrollAndSelection(t *testing.T) {
	spec := packexport.DefaultSpec(t.TempDir())
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 220)
	state.focus = exportFocusCards
	width, height := exportContentBounds(220, 30)
	if !state.handleNavigationKey(tea.KeyPressMsg{Code: tea.KeyPgDown}, width, height) {
		t.Fatal("pgdown not handled")
	}
	if state.cardRowOffset == 0 || state.cardIndex == 0 {
		t.Fatalf("after pgdown offset = %d, index = %d, want both moved", state.cardRowOffset, state.cardIndex)
	}
	if !state.handleNavigationKey(tea.KeyPressMsg{Code: tea.KeyPgUp}, width, height) {
		t.Fatal("pgup not handled")
	}
	if state.cardRowOffset != 0 || state.cardIndex != 0 {
		t.Fatalf("after pgup offset = %d, index = %d, want 0 and 0", state.cardRowOffset, state.cardIndex)
	}
}

func TestExportSpaceTogglesJSONL(t *testing.T) {
	spec := packexport.DefaultSpec(t.TempDir())
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 220)
	state.focus = exportFocusJSONLToggle
	before := state.values.JSONLEnabled
	if !state.handleNavigationKey(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}, 200, 30) {
		t.Fatal("space not handled")
	}
	if state.values.JSONLEnabled == before {
		t.Fatal("space did not toggle JSONL")
	}
}

func TestExportClickHitsSubmitWithNoticeShown(t *testing.T) {
	spec := packexport.DefaultSpec(t.TempDir())
	state := buildInitialExportState(exportValuesFromSpec(spec), buildExportCardsFromSpec(spec), 190)
	state.notice = noticeState{level: noticeLevelError, message: "Export settings save failed: disk full"}

	screenWidth, screenHeight := 220, 40
	contentWidth, contentHeight := exportContentBounds(screenWidth, screenHeight)
	metrics := state.contentMetrics(contentWidth, contentHeight)
	buttonWidth := lipgloss.Width(renderChoiceChip("Export", false))
	drawn := appendNoticeContent(screenWidth, state.notice, state.view(contentWidth, contentHeight))
	_, _, contentX, contentY := exportPanelContentOrigin(screenWidth, screenHeight, drawn)

	click := tea.MouseClickMsg{X: contentX + metrics.Width - buttonWidth + 1, Y: contentY + metrics.SettingsHeight}
	if _, handled := state.handleMouseClick(click, screenWidth, screenHeight, contentWidth, contentHeight); !handled || state.focus != exportFocusSubmit {
		t.Fatalf("click on the drawn Export button missed (handled = %v, focus = %v)", handled, state.focus)
	}
}

func TestExportEscapeWhileRunningReturnsToKeptForm(t *testing.T) {
	tmp := t.TempDir()
	t.Chdir(tmp)

	m := model{width: 100, height: 30, cfg: config.Default()}
	m, _ = openExportAction{}.applyToModel(m)
	es, _ := m.activeExportScreen()
	es.export.values.Title = "Kept Title"
	m.screens[exportView] = es

	_ = m.startExport(packexport.DefaultSpec(tmp))
	if m.state != exportingView {
		t.Fatalf("state = %d, want %d (exportingView)", m.state, exportingView)
	}

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	got := next.(model)
	if got.state != exportView {
		t.Fatalf("state = %d, want %d (exportView)", got.state, exportView)
	}
	es, _ = got.activeExportScreen()
	if es.running || es.cancel != nil {
		t.Fatal("expected export to be canceled")
	}

	got, _ = openExportAction{}.applyToModel(got.showScreen(mainMenuView))
	es, _ = got.activeExportScreen()
	if es.export.values.Title != "Kept Title" {
		t.Fatalf("title = %q, want the form kept across visits", es.export.values.Title)
	}
}
