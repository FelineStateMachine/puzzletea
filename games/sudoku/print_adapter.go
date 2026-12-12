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
	page, ok := pdfexport.LayoutGridPage(pdf, gridSize, gridSize, data.Rules, pdfexport.FitSudokuCellSize)
	if !ok {
		return nil
	}
	page.DrawGridLines(pdf, 25, sudokuLineWidth)
	for y, row := range data.Givens {
		for x, value := range row {
			if value >= 1 && value <= 9 {
				page.DrawCellText(pdf, x, y, strconv.Itoa(value), 0.62)
			}
		}
	}
	page.RenderRules(pdf)
	return nil
}

func sudokuLineWidth(index, count int) float64 {
	switch {
	case index == 0 || index == count:
		return 0.72
	case index%3 == 0:
		return 0.56
	default:
		return pdfexport.ThinGridLineMM
	}
}
