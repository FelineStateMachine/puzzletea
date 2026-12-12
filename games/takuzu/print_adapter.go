package takuzu

import (
	"strings"

	"codeberg.org/go-pdf/fpdf"
	pdfexport "github.com/FelineStateMachine/puzzletea/export/pdf"
	"github.com/FelineStateMachine/puzzletea/game"
)

var defaultTakuzuRules = []string{
	"No three equal adjacent in any row or column.",
	"Each row/column has equal 0 and 1 counts, and rows/columns are unique.",
}

// PrintData is a printable Takuzu grid. Takuzu+ fills in the relations and
// its own rules.
type PrintData struct {
	Size                int
	Givens              [][]string
	HorizontalRelations [][]string
	VerticalRelations   [][]string
	Rules               []string
}

// BuildPrintable decodes a Takuzu save into its printable givens.
func BuildPrintable(save []byte) (pdfexport.Printable, error) {
	var exported Save
	if ok, err := pdfexport.DecodeSave(save, &exported, "takuzu"); !ok || err != nil {
		return nil, err
	}
	if exported.Size <= 0 {
		return nil, nil
	}
	return &PrintData{
		Size:   exported.Size,
		Givens: PrintGivens(exported.Size, exported.State, exported.Provided),
		Rules:  defaultTakuzuRules,
	}, nil
}

// PrintGivens returns the provided digits of a saved grid, with "" for each
// open cell.
func PrintGivens(size int, state, provided string) [][]string {
	rows := pdfexport.SplitLines(state)
	mask := game.DecodeMask(provided, size, size)
	givens := make([][]string, size)
	for y := range givens {
		givens[y] = make([]string, size)
		if y >= len(rows) {
			continue
		}
		for x, r := range []rune(rows[y]) {
			if x < size && mask[y][x] && (r == '0' || r == '1') {
				givens[y][x] = string(r)
			}
		}
	}
	return givens
}

func (data *PrintData) RenderPDFBody(pdf *fpdf.Fpdf) error {
	renderTakuzuPage(pdf, data)
	return nil
}

type takuzuRelationSizing struct {
	fontSize     float64
	backdropSize float64
}

func renderTakuzuPage(pdf *fpdf.Fpdf, data *PrintData) {
	if data == nil || data.Size <= 0 {
		return
	}
	rules := data.Rules
	if len(rules) == 0 {
		rules = defaultTakuzuRules
	}

	size := data.Size
	pageW, pageH := pdf.GetPageSize()
	pageNo := pdf.PageNo()
	body := pdfexport.PuzzleBodyRect(pageW, pageH, pageNo)
	ruleLines := pdfexport.InstructionLineCount(pdf, body.W, rules)
	area := pdfexport.PuzzleBoardRect(pageW, pageH, pageNo, ruleLines)
	cellSize := pdfexport.FitCompactCellSize(size, size, area)
	if cellSize <= 0 {
		return
	}

	blockW := float64(size) * cellSize
	blockH := float64(size) * cellSize
	startX, startY := pdfexport.CenteredOrigin(area, size, size, cellSize)

	pdf.SetDrawColor(60, 60, 60)
	pdf.SetLineWidth(pdfexport.ThinGridLineMM)
	for y := range size {
		for x := range size {
			cellX := startX + float64(x)*cellSize
			cellY := startY + float64(y)*cellSize
			pdf.Rect(cellX, cellY, cellSize, cellSize, "D")
		}
	}

	pdf.SetDrawColor(130, 130, 130)
	pdf.SetLineWidth(pdfexport.MajorGridLineMM)
	for i := 2; i < size; i += 2 {
		x := startX + float64(i)*cellSize
		y := startY + float64(i)*cellSize
		pdf.Line(x, startY, x, startY+blockH)
		pdf.Line(startX, y, startX+blockW, y)
	}

	for y := range size {
		for x := range size {
			text := ""
			if y < len(data.Givens) && x < len(data.Givens[y]) {
				text = strings.TrimSpace(data.Givens[y][x])
			}
			if text == "" {
				continue
			}

			cellX := startX + float64(x)*cellSize
			cellY := startY + float64(y)*cellSize
			drawTakuzuGiven(pdf, cellX, cellY, cellSize, size, text)
		}
	}

	drawTakuzuRelations(pdf, data, startX, startY, cellSize)

	pdf.SetDrawColor(35, 35, 35)
	pdf.SetLineWidth(pdfexport.OuterBorderLineMM)
	pdf.Rect(startX, startY, blockW, blockH, "D")

	ruleY := pdfexport.InstructionY(startY+blockH, pageH, ruleLines)
	pdfexport.RenderInstructions(pdf, body.X, ruleY, body.W, rules)
}

func drawTakuzuRelations(pdf *fpdf.Fpdf, data *PrintData, startX, startY, cellSize float64) {
	if data == nil {
		return
	}

	pdf.SetTextColor(95, 95, 95)
	sizing := takuzuRelationSizingFor(cellSize, data.Size)
	pdf.SetFont(pdfexport.SansFontFamily, "B", sizing.fontSize)
	pdf.SetFillColor(255, 255, 255)

	for y, row := range data.HorizontalRelations {
		for x, value := range row {
			if strings.TrimSpace(value) == "" {
				continue
			}

			centerX := startX + float64(x+1)*cellSize
			centerY := startY + float64(y)*cellSize + cellSize/2
			drawTakuzuRelation(pdf, centerX, centerY, sizing, value)
		}
	}

	for y, row := range data.VerticalRelations {
		for x, value := range row {
			if strings.TrimSpace(value) == "" {
				continue
			}

			centerX := startX + float64(x)*cellSize + cellSize/2
			centerY := startY + float64(y+1)*cellSize
			drawTakuzuRelation(pdf, centerX, centerY, sizing, value)
		}
	}
}

func drawTakuzuRelation(pdf *fpdf.Fpdf, centerX, centerY float64, sizing takuzuRelationSizing, value string) {
	left := centerX - sizing.backdropSize/2
	top := centerY - sizing.backdropSize/2
	lineH := sizing.fontSize * 0.9

	pdf.Rect(left, top, sizing.backdropSize, sizing.backdropSize, "F")
	pdf.SetXY(left, centerY-lineH/2)
	pdf.CellFormat(sizing.backdropSize, lineH, value, "", 0, "C", false, 0, "")
}

func drawTakuzuGiven(pdf *fpdf.Fpdf, x, y, cellSize float64, size int, text string) {
	fontSize := takuzuGivenFontSize(cellSize, size)

	pdf.SetTextColor(pdfexport.PrimaryTextGray, pdfexport.PrimaryTextGray, pdfexport.PrimaryTextGray)
	pdf.SetFont(pdfexport.SansFontFamily, "B", fontSize)
	lineH := fontSize * 0.9
	pdf.SetXY(x, y+(cellSize-lineH)/2)
	pdf.CellFormat(cellSize, lineH, text, "", 0, "C", false, 0, "")
}

func takuzuGivenFontSize(cellSize float64, size int) float64 {
	fontSize := pdfexport.StandardCellFontSize(cellSize, 0.68)
	switch {
	case size >= 14:
		fontSize *= 0.94
	case size >= 12:
		fontSize *= 0.97
	}
	return pdfexport.ClampStandardCellFontSize(fontSize)
}

func takuzuRelationSizingFor(cellSize float64, size int) takuzuRelationSizing {
	fontSize := cellSize * 0.48
	if size >= 12 {
		fontSize *= 0.94
	}
	if size >= 14 {
		fontSize *= 0.90
	}

	if fontSize < 6.2 {
		fontSize = 6.2
	}
	if fontSize > 8.4 {
		fontSize = 8.4
	}

	backdropSize := fontSize + max(0.25, cellSize*0.04)
	if maxSize := cellSize * 0.58; backdropSize > maxSize {
		backdropSize = maxSize
	}

	return takuzuRelationSizing{
		fontSize:     fontSize,
		backdropSize: backdropSize,
	}
}
