package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const logo = "puzzletea"

const (
	homeCursor       = "▸ "
	homeNoCursor     = "  "
	homeLabelGap     = 3
	homeMinDetail    = 12
	homeMaxDetail    = 44
	homeRoomyHeight  = 30
	homeTightHeight  = 22
	homeFrameBorder  = 1
	homeCompactPadX  = 3
	homeCompactPadY  = 1
	homeRoomyPadX    = 4
	homeRoomyPadY    = 2
	homeFrameMinimum = 20
)

// HomeItem is one selectable row on the home screen.
type HomeItem struct {
	Action string
	Label  string
	// Key is a single-character shortcut. It is underlined inside Label, so
	// it should be a letter the label contains.
	Key string
	// Detail is live context shown beside the label, such as the puzzle a
	// resume would open.
	Detail string
}

// HomeSection is a titled group of home items.
type HomeSection struct {
	Title string
	Items []HomeItem
}

// HomeMenu is the app's landing screen: every destination on one level,
// grouped into sections, each row carrying a shortcut key and live detail.
type HomeMenu struct {
	sections []HomeSection
	cursor   int
}

// NewHomeMenu builds a home menu. Empty sections are dropped.
func NewHomeMenu(sections []HomeSection) HomeMenu {
	kept := make([]HomeSection, 0, len(sections))
	for _, section := range sections {
		if len(section.Items) > 0 {
			kept = append(kept, section)
		}
	}
	return HomeMenu{sections: kept}
}

// Len reports the number of selectable items.
func (m HomeMenu) Len() int {
	n := 0
	for _, section := range m.sections {
		n += len(section.Items)
	}
	return n
}

func (m HomeMenu) items() []HomeItem {
	items := make([]HomeItem, 0, m.Len())
	for _, section := range m.sections {
		items = append(items, section.Items...)
	}
	return items
}

// Cursor reports the index of the selected item.
func (m HomeMenu) Cursor() int {
	return m.cursor
}

// SetCursor selects the item at index, clamped to the valid range.
func (m *HomeMenu) SetCursor(index int) {
	m.cursor = max(min(index, m.Len()-1), 0)
}

// CursorUp moves the selection up, wrapping around.
func (m *HomeMenu) CursorUp() {
	if m.Len() == 0 {
		return
	}
	m.cursor = (m.cursor - 1 + m.Len()) % m.Len()
}

// CursorDown moves the selection down, wrapping around.
func (m *HomeMenu) CursorDown() {
	if m.Len() == 0 {
		return
	}
	m.cursor = (m.cursor + 1) % m.Len()
}

// Selected returns the selected item.
func (m HomeMenu) Selected() (HomeItem, bool) {
	items := m.items()
	if m.cursor < 0 || m.cursor >= len(items) {
		return HomeItem{}, false
	}
	return items[m.cursor], true
}

// SelectedAction returns the selected item's action, or "" when empty.
func (m HomeMenu) SelectedAction() string {
	item, _ := m.Selected()
	return item.Action
}

// SelectAction moves the cursor to the item with the given action.
func (m *HomeMenu) SelectAction(action string) bool {
	for i, item := range m.items() {
		if item.Action == action {
			m.cursor = i
			return true
		}
	}
	return false
}

// SelectKey moves the cursor to the item whose shortcut matches key.
func (m *HomeMenu) SelectKey(key string) bool {
	if key == "" {
		return false
	}
	for i, item := range m.items() {
		if strings.EqualFold(item.Key, key) {
			m.cursor = i
			return true
		}
	}
	return false
}

// HomeLayout places the home panel inside a terminal of the given size.
type HomeLayout struct {
	// X and Y are the panel's top-left corner.
	X, Y int
	// Width and Height are the panel's outer size.
	Width, Height int
	// itemRows maps a screen row to an item index.
	itemRows map[int]int
}

// ItemAt returns the item index under a screen coordinate.
func (l HomeLayout) ItemAt(x, y int) (int, bool) {
	if x <= l.X || x >= l.X+l.Width-1 {
		return 0, false
	}
	index, ok := l.itemRows[y]
	return index, ok
}

type homeRender struct {
	panel    string
	itemRows map[int]int // panel-relative row -> item index
}

func (m HomeMenu) render(width, height int, signature, footer string) homeRender {
	// Three densities: roomy on tall terminals, compact by default, and
	// tight (no blank rows at all) when even compact would not fit.
	padX, padY := homeCompactPadX, homeCompactPadY
	roomy := height >= homeRoomyHeight
	tight := height < homeTightHeight
	switch {
	case roomy:
		padX, padY = homeRoomyPadX, homeRoomyPadY
	case tight:
		padY = 0
	}

	labelWidth := 0
	detailWidth := 0
	for _, item := range m.items() {
		labelWidth = max(labelWidth, lipgloss.Width(item.Label))
		detailWidth = max(detailWidth, lipgloss.Width(item.Detail))
	}
	chrome := 2*(homeFrameBorder+padX) + lipgloss.Width(homeCursor) + labelWidth + homeLabelGap
	detailWidth = min(detailWidth, homeMaxDetail, max(width-chrome, 0))
	if detailWidth < homeMinDetail {
		detailWidth = 0
	}
	rowWidth := lipgloss.Width(homeCursor) + labelWidth
	if detailWidth > 0 {
		rowWidth += homeLabelGap + detailWidth
	}
	rowWidth = max(rowWidth, homeFrameMinimum, lipgloss.Width(footer))

	var lines []string
	header := LogoStyle().Margin(0).Render(logo)
	if signature != "" {
		gap := rowWidth - lipgloss.Width(header) - lipgloss.Width(signature)
		if gap >= 2 {
			header += strings.Repeat(" ", gap) + DimItemStyle().Render(signature)
		}
	}
	if roomy {
		lines = append(lines, "")
	}
	lines = append(lines, header)
	if roomy {
		lines = append(lines, "")
	}

	itemRows := make(map[int]int)
	index := 0
	top := homeFrameBorder + padY
	for _, section := range m.sections {
		if !tight {
			lines = append(lines, "")
		}
		lines = append(lines, HomeSectionStyle().Render(section.Title))
		for _, item := range section.Items {
			itemRows[top+len(lines)] = index
			lines = append(lines, m.renderItem(item, index == m.cursor, labelWidth, detailWidth))
			index++
		}
	}
	if !tight {
		lines = append(lines, "")
	}
	lines = append(lines, footer)

	frame := MainMenuFrame().Padding(padY, padX)
	body := lipgloss.NewStyle().Width(rowWidth).Render(strings.Join(lines, "\n"))
	return homeRender{panel: frame.Render(body), itemRows: itemRows}
}

func (m HomeMenu) renderItem(item HomeItem, selected bool, labelWidth, detailWidth int) string {
	cursor := homeNoCursor
	labelStyle := NormalItemStyle()
	detailStyle := DimItemStyle()
	if selected {
		cursor = CursorStyle().Render(homeCursor)
		labelStyle = SelectedItemStyle()
		detailStyle = NormalItemStyle()
	}

	label := renderShortcutLabel(item.Label, item.Key, labelStyle)
	label += strings.Repeat(" ", max(labelWidth-lipgloss.Width(item.Label), 0))
	if detailWidth == 0 || item.Detail == "" {
		return cursor + label
	}
	detail := ansi.Truncate(item.Detail, detailWidth, "…")
	return cursor + label + strings.Repeat(" ", homeLabelGap) + detailStyle.Render(detail)
}

// renderShortcutLabel styles a label and underlines its shortcut letter.
func renderShortcutLabel(label, key string, style lipgloss.Style) string {
	at := -1
	if key != "" {
		at = strings.Index(strings.ToLower(label), strings.ToLower(key))
	}
	if at < 0 {
		return style.Render(label)
	}
	end := at + len(key)
	return style.Render(label[:at]) +
		style.Underline(true).Render(label[at:end]) +
		style.Render(label[end:])
}

// Layout reports where View draws the panel and its items.
func (m HomeMenu) Layout(width, height int, signature, footer string) HomeLayout {
	rendered := m.render(width, height, signature, footer)
	panelWidth := lipgloss.Width(rendered.panel)
	panelHeight := lipgloss.Height(rendered.panel)
	layout := HomeLayout{
		X:        max((width-panelWidth)/2, 0),
		Y:        max((height-panelHeight)/2, 0),
		Width:    panelWidth,
		Height:   panelHeight,
		itemRows: make(map[int]int, len(rendered.itemRows)),
	}
	for row, index := range rendered.itemRows {
		layout.itemRows[layout.Y+row] = index
	}
	return layout
}

// View renders the home panel centered in the terminal. Anything in below
// (a notice, say) is drawn under the panel without moving it, so item
// positions always match Layout.
func (m HomeMenu) View(width, height int, signature, footer, below string) string {
	rendered := m.render(width, height, signature, footer)
	layout := m.Layout(width, height, signature, footer)

	var b strings.Builder
	b.WriteString(strings.Repeat("\n", layout.Y))
	b.WriteString(indentBlock(rendered.panel, layout.X))
	if below != "" {
		b.WriteString("\n\n")
		b.WriteString(indentBlock(below, max((width-lipgloss.Width(below))/2, 0)))
	}
	return b.String()
}

func indentBlock(block string, n int) string {
	if n <= 0 {
		return block
	}
	pad := strings.Repeat(" ", n)
	lines := strings.Split(block, "\n")
	for i, line := range lines {
		lines[i] = pad + line
	}
	return strings.Join(lines, "\n")
}
