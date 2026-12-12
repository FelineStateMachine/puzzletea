// Package markdown renders the small Markdown subset used by game help files
// and debug overlays as styled terminal text.
//
// It supports ATX headings, paragraphs, bullet and numbered lists (with
// indented continuation lines), block quotes, horizontal rules, pipe tables,
// and inline code, bold and italic spans. Anything else is shown as plain
// text.
package markdown

import (
	"image/color"
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/FelineStateMachine/puzzletea/theme"
	"github.com/charmbracelet/x/ansi"
)

// Render renders src wrapped to width cells using colors from p.
func Render(src string, width int, p theme.Palette) string {
	width = max(width, 10)
	r := renderer{width: width, st: newStyles(p)}
	blocks := r.blocks(parseBlocks(src))
	return strings.Join(blocks, "\n\n")
}

type styles struct {
	text, heading, h1, h2, h3, h4, dim, rule, bullet, code, strong, emph lipgloss.Style
	border                                                               color.Color
}

func newStyles(p theme.Palette) styles {
	fg := lipgloss.NewStyle().Foreground(p.FG)
	bold := lipgloss.NewStyle().Bold(true)
	return styles{
		text:    fg,
		heading: bold.Foreground(p.Accent),
		h1:      bold.Foreground(p.Accent),
		h2:      bold.Foreground(p.AccentSoft),
		h3:      bold.Foreground(p.Info),
		h4:      bold.Foreground(p.Secondary),
		dim:     lipgloss.NewStyle().Foreground(p.TextDim),
		rule:    lipgloss.NewStyle().Foreground(p.Border),
		bullet:  lipgloss.NewStyle().Foreground(p.Accent),
		code:    lipgloss.NewStyle().Foreground(p.AccentSoft).Background(p.Surface),
		strong:  bold.Foreground(p.AccentSoft),
		emph:    lipgloss.NewStyle().Italic(true).Foreground(p.Secondary),
		border:  p.Border,
	}
}

type blockKind int

const (
	blockParagraph blockKind = iota
	blockHeading
	blockRule
	blockList
	blockQuote
	blockTable
)

type block struct {
	kind  blockKind
	level int      // heading level
	text  string   // paragraph, heading, quote
	items []string // list items
	marks []string // list markers ("•" or "1.")
	rows  [][]string
}

var (
	headingRE  = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	ruleRE     = regexp.MustCompile(`^\s*([-*_])(\s*[-*_]){2,}\s*$`)
	bulletRE   = regexp.MustCompile(`^\s*[-*+]\s+(.*)$`)
	numberedRE = regexp.MustCompile(`^\s*(\d+)[.)]\s+(.*)$`)
	tableSepRE = regexp.MustCompile(`^\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?$`)
)

func parseBlocks(src string) []block {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var out []block
	for i := 0; i < len(lines); {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			i++
		case headingRE.MatchString(trimmed):
			m := headingRE.FindStringSubmatch(trimmed)
			out = append(out, block{kind: blockHeading, level: len(m[1]), text: m[2]})
			i++
		case ruleRE.MatchString(trimmed):
			out = append(out, block{kind: blockRule})
			i++
		case strings.HasPrefix(trimmed, "|"):
			b := block{kind: blockTable}
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|"); i++ {
				row := strings.TrimSpace(lines[i])
				if tableSepRE.MatchString(row) {
					continue
				}
				b.rows = append(b.rows, splitRow(row))
			}
			out = append(out, b)
		case strings.HasPrefix(trimmed, ">"):
			var parts []string
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">"); i++ {
				parts = append(parts, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")))
			}
			out = append(out, block{kind: blockQuote, text: strings.Join(parts, " ")})
		case bulletRE.MatchString(line) || numberedRE.MatchString(line):
			b := block{kind: blockList}
			for i < len(lines) {
				l := lines[i]
				if m := bulletRE.FindStringSubmatch(l); m != nil {
					b.items = append(b.items, m[1])
					b.marks = append(b.marks, "•")
				} else if m := numberedRE.FindStringSubmatch(l); m != nil {
					b.items = append(b.items, m[2])
					b.marks = append(b.marks, m[1]+".")
				} else if strings.TrimSpace(l) != "" && startsIndented(l) && len(b.items) > 0 {
					b.items[len(b.items)-1] += " " + strings.TrimSpace(l)
				} else {
					break
				}
				i++
			}
			out = append(out, b)
		default:
			var parts []string
			for ; i < len(lines); i++ {
				t := strings.TrimSpace(lines[i])
				if t == "" || (len(parts) > 0 && startsBlock(lines[i])) {
					break
				}
				parts = append(parts, t)
			}
			out = append(out, block{kind: blockParagraph, text: strings.Join(parts, " ")})
		}
	}
	return out
}

func startsIndented(line string) bool {
	return strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
}

func startsBlock(line string) bool {
	t := strings.TrimSpace(line)
	return headingRE.MatchString(t) || ruleRE.MatchString(t) || strings.HasPrefix(t, "|") ||
		strings.HasPrefix(t, ">") || bulletRE.MatchString(line) || numberedRE.MatchString(line)
}

func splitRow(row string) []string {
	row = strings.TrimSuffix(strings.TrimPrefix(row, "|"), "|")
	cells := strings.Split(row, "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

type renderer struct {
	width int
	st    styles
}

func (r renderer) blocks(bs []block) []string {
	out := make([]string, 0, len(bs))
	for _, b := range bs {
		out = append(out, r.block(b))
	}
	return out
}

func (r renderer) block(b block) string {
	switch b.kind {
	case blockHeading:
		style := r.st.heading
		switch b.level {
		case 1:
			style = r.st.h1
		case 2:
			style = r.st.h2
		case 3:
			style = r.st.h3
		case 4, 5:
			style = r.st.h4
		case 6:
			style = r.st.dim.Bold(true)
		}
		return r.wrap(b.text, style, r.width, "")
	case blockRule:
		return r.st.rule.Render(strings.Repeat("─", r.width))
	case blockQuote:
		bar := r.st.dim.Render("│ ")
		return r.wrap(b.text, r.st.dim, r.width-2, bar)
	case blockList:
		markW := 0
		for _, m := range b.marks {
			markW = max(markW, ansi.StringWidth(m))
		}
		items := make([]string, len(b.items))
		for i, item := range b.items {
			mark := r.st.bullet.Render(padRight(b.marks[i], markW)) + " "
			body := r.wrap(item, r.st.text, r.width-markW-1, "")
			indent := strings.Repeat(" ", markW+1)
			lines := strings.Split(body, "\n")
			for j := range lines {
				if j == 0 {
					lines[j] = mark + lines[j]
				} else {
					lines[j] = indent + lines[j]
				}
			}
			items[i] = strings.Join(lines, "\n")
		}
		return strings.Join(items, "\n")
	case blockTable:
		return r.table(b.rows)
	default:
		return r.wrap(b.text, r.st.text, r.width, "")
	}
}

func (r renderer) table(rows [][]string) string {
	if len(rows) == 0 {
		return ""
	}
	cols := 0
	for _, row := range rows {
		cols = max(cols, len(row))
	}
	render := func(row []string) []string {
		out := make([]string, cols)
		for i := range out {
			if i < len(row) {
				out[i] = r.inline(row[i], r.st.text)
			}
		}
		return out
	}
	header := render(rows[0])
	for i := range header {
		header[i] = r.st.heading.Render(ansi.Strip(header[i]))
	}
	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(r.st.border)).
		BorderTop(false).BorderBottom(false).BorderLeft(false).BorderRight(false).
		BorderHeader(true).BorderColumn(true).BorderRow(false).
		StyleFunc(func(int, int) lipgloss.Style { return lipgloss.NewStyle().Padding(0, 1) }).
		Headers(header...)
	for _, row := range rows[1:] {
		t.Row(render(row)...)
	}
	if lipgloss.Width(t.String()) > r.width {
		t.Width(r.width)
	}
	return t.String()
}

func padRight(s string, w int) string {
	return s + strings.Repeat(" ", max(w-ansi.StringWidth(s), 0))
}

// span is a run of text with one inline style.
type span struct {
	text  string
	style lipgloss.Style
}

// spans splits inline Markdown into styled runs.
func (r renderer) spans(text string, base lipgloss.Style) []span {
	var out []span
	var plain strings.Builder
	flush := func() {
		if plain.Len() > 0 {
			out = append(out, span{plain.String(), base})
			plain.Reset()
		}
	}
	for i := 0; i < len(text); {
		switch {
		case text[i] == '`':
			if end := strings.IndexByte(text[i+1:], '`'); end >= 0 {
				flush()
				out = append(out, span{text[i+1 : i+1+end], r.st.code})
				i += end + 2
				continue
			}
		case strings.HasPrefix(text[i:], "**") || strings.HasPrefix(text[i:], "__"):
			delim := text[i : i+2]
			if end := strings.Index(text[i+2:], delim); end > 0 {
				flush()
				out = append(out, span{text[i+2 : i+2+end], r.st.strong})
				i += end + 4
				continue
			}
		case (text[i] == '*' || text[i] == '_') && i+1 < len(text) && text[i+1] != ' ' &&
			(i == 0 || !isWordByte(text[i-1])):
			delim := text[i]
			if end := strings.IndexByte(text[i+1:], delim); end > 0 && text[i+end] != ' ' {
				flush()
				out = append(out, span{text[i+1 : i+1+end], r.st.emph})
				i += end + 2
				continue
			}
		}
		plain.WriteByte(text[i])
		i++
	}
	flush()
	return out
}

func isWordByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// inline renders text on one line without wrapping.
func (r renderer) inline(text string, base lipgloss.Style) string {
	var sb strings.Builder
	for _, s := range r.spans(text, base) {
		sb.WriteString(s.style.Render(s.text))
	}
	return sb.String()
}

// wrap renders inline Markdown and word-wraps it to width. Each word is
// styled on its own so no escape sequence spans a line break.
func (r renderer) wrap(text string, base lipgloss.Style, width int, prefix string) string {
	width = max(width, 1)
	type word struct {
		rendered string
		width    int
	}
	var words []word
	var cur word
	pending := false
	endWord := func() {
		if pending {
			words = append(words, cur)
			cur, pending = word{}, false
		}
	}
	for _, s := range r.spans(text, base) {
		fields := strings.FieldsFunc(s.text, func(c rune) bool { return c == ' ' })
		if strings.HasPrefix(s.text, " ") {
			endWord()
		}
		for j, f := range fields {
			if j > 0 {
				endWord()
			}
			cur.rendered += s.style.Render(f)
			cur.width += ansi.StringWidth(f)
			pending = true
		}
		if strings.HasSuffix(s.text, " ") {
			endWord()
		}
	}
	endWord()

	space := base.Render(" ")
	var lines []string
	var line strings.Builder
	lineW := 0
	for _, w := range words {
		if lineW > 0 && lineW+1+w.width > width {
			lines = append(lines, prefix+line.String())
			line.Reset()
			lineW = 0
		}
		if lineW > 0 {
			line.WriteString(space)
			lineW++
		}
		line.WriteString(w.rendered)
		lineW += w.width
	}
	if lineW > 0 || len(lines) == 0 {
		lines = append(lines, prefix+line.String())
	}
	return strings.Join(lines, "\n")
}
