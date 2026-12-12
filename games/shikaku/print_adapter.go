package shikaku

import (
	"strconv"
	"unicode/utf8"

	"codeberg.org/go-pdf/fpdf"
	pdfexport "github.com/FelineStateMachine/puzzletea/export/pdf"
)

type printData struct {
	Width  int
	Height int
	Clues  [][]int
}

// BuildPrintable decodes a Shikaku save into its printable clue grid.
func BuildPrintable(save []byte) (pdfexport.Printable, error) {
	var exported Save
	if ok, err := pdfexport.DecodeSave(save, &exported, "shikaku"); !ok || err != nil {
		return nil, err
	}
	if exported.Width <= 0 || exported.Height <= 0 {
		return nil, nil
	}

	clues := make([][]int, exported.Height)
	for y := range clues {
		clues[y] = make([]int, exported.Width)
	}
	for _, clue := range exported.Clues {
		if clue.X < 0 || clue.X >= exported.Width || clue.Y < 0 || clue.Y >= exported.Height || clue.Value <= 0 {
			continue
		}
		clues[clue.Y][clue.X] = clue.Value
	}
	return &printData{Width: exported.Width, Height: exported.Height, Clues: clues}, nil
}

func (data *printData) RenderPDFBody(pdf *fpdf.Fpdf) error {
	renderShikakuPage(pdf, data)
	return nil
}

func renderShikakuPage(pdf *fpdf.Fpdf, data *printData) {
	if data == nil || data.Width <= 0 || data.Height <= 0 {
		return
	}

	pageW, pageH := pdf.GetPageSize()
	pageNo := pdf.PageNo()
	body := pdfexport.PuzzleBodyRect(pageW, pageH, pageNo)
	rules := []string{"Partition into rectangles where each clue equals its rectangle area."}
	ruleLines := pdfexport.InstructionLineCount(pdf, body.W, rules)
	area := pdfexport.PuzzleBoardRect(pageW, pageH, pageNo, ruleLines)
	cellSize := pdfexport.FitCompactCellSize(data.Width, data.Height, area)
	if cellSize <= 0 {
		return
	}

	blockW := float64(data.Width) * cellSize
	blockH := float64(data.Height) * cellSize
	startX, startY := pdfexport.CenteredOrigin(area, data.Width, data.Height, cellSize)

	pdf.SetDrawColor(55, 55, 55)
	pdf.SetLineWidth(pdfexport.ThinGridLineMM)
	for y := 0; y < data.Height; y++ {
		for x := 0; x < data.Width; x++ {
			cellX := startX + float64(x)*cellSize
			cellY := startY + float64(y)*cellSize
			pdf.Rect(cellX, cellY, cellSize, cellSize, "D")

			if y >= len(data.Clues) || x >= len(data.Clues[y]) || data.Clues[y][x] <= 0 {
				continue
			}
			drawShikakuClue(pdf, cellX, cellY, cellSize, data.Clues[y][x])
		}
	}

	pdf.SetDrawColor(35, 35, 35)
	pdf.SetLineWidth(pdfexport.OuterBorderLineMM)
	pdf.Rect(startX, startY, blockW, blockH, "D")

	ruleY := pdfexport.InstructionY(startY+blockH, pageH, ruleLines)
	pdfexport.RenderInstructions(pdf, body.X, ruleY, body.W, rules)
}

func drawShikakuClue(pdf *fpdf.Fpdf, x, y, cellSize float64, value int) {
	text := strconv.Itoa(value)
	fontSize := pdfexport.StandardCellFontSize(cellSize, 0.58)
	runeCount := utf8.RuneCountInString(text)
	switch {
	case runeCount >= 3:
		fontSize *= 0.72
	case runeCount == 2:
		fontSize *= 0.84
	}
	fontSize = pdfexport.ClampStandardCellFontSize(fontSize)

	pdf.SetTextColor(pdfexport.PrimaryTextGray, pdfexport.PrimaryTextGray, pdfexport.PrimaryTextGray)
	pdf.SetFont(pdfexport.SansFontFamily, "B", fontSize)
	lineH := fontSize * 0.92
	pdf.SetXY(x, y+(cellSize-lineH)/2)
	pdf.CellFormat(cellSize, lineH, text, "", 0, "C", false, 0, "")
}
