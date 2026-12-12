package sudoku

import (
	"strconv"

	"codeberg.org/go-pdf/fpdf"
	pdfexport "github.com/FelineStateMachine/puzzletea/export/pdf"
)

// PrintData is a printable 9x9 board: its givens and the rules printed
// under it. Sudoku RGB prints with its own rules.
type PrintData struct {
	Givens [gridSize][gridSize]int
	Rules  []string
}

// BuildPrintable decodes a Sudoku save into its printable givens.
func BuildPrintable(save []byte) (pdfexport.Printable, error) {
	return BuildBoardPrintable(save, "sudoku", 9, []string{"Fill rows, columns, and 3x3 boxes with 1-9"})
}

// BuildBoardPrintable decodes a 9x9 board save whose givens run 1 to
// maxValue.
func BuildBoardPrintable(save []byte, game string, maxValue int, rules []string) (pdfexport.Printable, error) {
	var exported Save
	if ok, err := pdfexport.DecodeSave(save, &exported, game); !ok || err != nil {
		return nil, err
	}

	data := &PrintData{Rules: rules}
	for _, cell := range exported.Provided {
		if cell.X < 0 || cell.X >= gridSize || cell.Y < 0 || cell.Y >= gridSize || cell.V < 1 || cell.V > maxValue {
			continue
		}
		data.Givens[cell.Y][cell.X] = cell.V
	}
	return data, nil
}

func (data *PrintData) RenderPDFBody(pdf *fpdf.Fpdf) error {
	renderSudokuPage(pdf, data)
	return nil
}

func renderSudokuPage(pdf *fpdf.Fpdf, data *PrintData) {
	if data == nil {
		return
	}

	pageW, pageH := pdf.GetPageSize()
	pageNo := pdf.PageNo()
	body := pdfexport.PuzzleBodyRect(pageW, pageH, pageNo)
	rules := data.Rules
	ruleLines := pdfexport.InstructionLineCount(pdf, body.W, rules)
	area := pdfexport.PuzzleBoardRect(pageW, pageH, pageNo, ruleLines)
	cellSize := pdfexport.FitSudokuCellSize(9, 9, area)
	if cellSize <= 0 {
		return
	}

	boardH := 9.0 * cellSize
	startX, startY := pdfexport.CenteredOrigin(area, 9, 9, cellSize)

	drawSudokuGridLines(pdf, startX, startY, cellSize)
	drawSudokuGivens(pdf, startX, startY, cellSize, data.Givens)

	ruleY := pdfexport.InstructionY(startY+boardH, pageH, ruleLines)
	pdfexport.RenderInstructions(pdf, body.X, ruleY, body.W, rules)
}

func drawSudokuGridLines(pdf *fpdf.Fpdf, startX, startY, cellSize float64) {
	pdf.SetDrawColor(25, 25, 25)

	for i := range 10 {
		x := startX + float64(i)*cellSize
		pdf.SetLineWidth(sudokuLineWidthFor(i))
		pdf.Line(x, startY, x, startY+9.0*cellSize)
	}

	for i := range 10 {
		y := startY + float64(i)*cellSize
		pdf.SetLineWidth(sudokuLineWidthFor(i))
		pdf.Line(startX, y, startX+9.0*cellSize, y)
	}
}

func sudokuLineWidthFor(index int) float64 {
	switch {
	case index == 0 || index == 9:
		return 0.72
	case index%3 == 0:
		return 0.56
	default:
		return pdfexport.ThinGridLineMM
	}
}

func drawSudokuGivens(pdf *fpdf.Fpdf, startX, startY, cellSize float64, givens [gridSize][gridSize]int) {
	fontSize := pdfexport.StandardCellFontSize(cellSize, 0.62)
	lineH := fontSize * 0.85
	pdf.SetFont(pdfexport.SansFontFamily, "B", fontSize)
	pdf.SetTextColor(pdfexport.PrimaryTextGray, pdfexport.PrimaryTextGray, pdfexport.PrimaryTextGray)

	for y := range 9 {
		for x := range 9 {
			value := givens[y][x]
			if value < 1 || value > 9 {
				continue
			}
			cellX := startX + float64(x)*cellSize
			cellY := startY + float64(y)*cellSize
			pdf.SetXY(cellX, cellY+(cellSize-lineH)/2)
			pdf.CellFormat(cellSize, lineH, strconv.Itoa(value), "", 0, "C", false, 0, "")
		}
	}
}
