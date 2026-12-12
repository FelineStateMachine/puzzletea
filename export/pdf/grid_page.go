package pdfexport

import (
	"unicode/utf8"

	"codeberg.org/go-pdf/fpdf"
)

// GridPage is a puzzle page laid out around a cols×rows grid: the board is
// centered in the space above the rules, and the rules sit under it.
type GridPage struct {
	X, Y       float64 // top-left corner of the grid
	Cell       float64 // cell edge length
	Cols, Rows int

	body      Rect
	pageH     float64
	rules     []string
	ruleLines int
}

// CellFit picks a cell size for a cols×rows board inside area, such as
// FitCompactCellSize or FitSudokuCellSize.
type CellFit func(cols, rows int, area Rect) float64

// LayoutGridPage lays out the current page for a cols×rows grid with the
// given rules. It reports false when the grid does not fit.
func LayoutGridPage(pdf *fpdf.Fpdf, cols, rows int, rules []string, fit CellFit) (GridPage, bool) {
	if cols <= 0 || rows <= 0 {
		return GridPage{}, false
	}
	pageW, pageH := pdf.GetPageSize()
	pageNo := pdf.PageNo()
	body := PuzzleBodyRect(pageW, pageH, pageNo)
	ruleLines := InstructionLineCount(pdf, body.W, rules)
	area := PuzzleBoardRect(pageW, pageH, pageNo, ruleLines)
	cell := fit(cols, rows, area)
	if cell <= 0 {
		return GridPage{}, false
	}
	x, y := CenteredOrigin(area, cols, rows, cell)
	return GridPage{
		X: x, Y: y, Cell: cell, Cols: cols, Rows: rows,
		body: body, pageH: pageH, rules: rules, ruleLines: ruleLines,
	}, true
}

// Width is the grid's width.
func (g GridPage) Width() float64 { return float64(g.Cols) * g.Cell }

// Height is the grid's height.
func (g GridPage) Height() float64 { return float64(g.Rows) * g.Cell }

// CellOrigin is the top-left corner of cell (x, y).
func (g GridPage) CellOrigin(x, y int) (float64, float64) {
	return g.X + float64(x)*g.Cell, g.Y + float64(y)*g.Cell
}

// DrawGridLines strokes every grid line once, in the given gray. lineWidth
// gets the line's index and the number of cells along that axis, so 0 and
// count are the outer edges.
func (g GridPage) DrawGridLines(pdf *fpdf.Fpdf, gray int, lineWidth func(index, count int) float64) {
	pdf.SetDrawColor(gray, gray, gray)
	right, bottom := g.X+g.Width(), g.Y+g.Height()
	for i := 0; i <= g.Cols; i++ {
		x := g.X + float64(i)*g.Cell
		pdf.SetLineWidth(lineWidth(i, g.Cols))
		pdf.Line(x, g.Y, x, bottom)
	}
	for i := 0; i <= g.Rows; i++ {
		y := g.Y + float64(i)*g.Cell
		pdf.SetLineWidth(lineWidth(i, g.Rows))
		pdf.Line(g.X, y, right, y)
	}
}

// DrawCompactGrid draws thin cell lines and a heavier outer border, the
// frame shared by the plain clue-grid games.
func (g GridPage) DrawCompactGrid(pdf *fpdf.Fpdf) {
	g.DrawGridLines(pdf, 55, func(int, int) float64 { return ThinGridLineMM })
	pdf.SetDrawColor(35, 35, 35)
	pdf.SetLineWidth(OuterBorderLineMM)
	pdf.Rect(g.X, g.Y, g.Width(), g.Height(), "D")
}

// RenderRules prints the page's rules under the grid.
func (g GridPage) RenderRules(pdf *fpdf.Fpdf) {
	ruleY := InstructionY(g.Y+g.Height(), g.pageH, g.ruleLines)
	RenderInstructions(pdf, g.body.X, ruleY, g.body.W, g.rules)
}

// DrawCellText centers bold text in cell (x, y). scale sizes the font
// against the cell, and two- and three-character text shrinks to fit.
func (g GridPage) DrawCellText(pdf *fpdf.Fpdf, x, y int, text string, scale float64) {
	if text == "" {
		return
	}
	fontSize := StandardCellFontSize(g.Cell, scale)
	switch n := utf8.RuneCountInString(text); {
	case n >= 3:
		fontSize *= 0.72
	case n == 2:
		fontSize *= 0.84
	}
	fontSize = ClampStandardCellFontSize(fontSize)

	cellX, cellY := g.CellOrigin(x, y)
	pdf.SetTextColor(PrimaryTextGray, PrimaryTextGray, PrimaryTextGray)
	pdf.SetFont(SansFontFamily, "B", fontSize)
	lineH := fontSize * 0.92
	pdf.SetXY(cellX, cellY+(g.Cell-lineH)/2)
	pdf.CellFormat(g.Cell, lineH, text, "", 0, "C", false, 0, "")
}
