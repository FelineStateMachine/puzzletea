package rippleeffect

import (
	"strconv"

	"codeberg.org/go-pdf/fpdf"
	pdfexport "github.com/FelineStateMachine/puzzletea/export/pdf"
)

type printData struct {
	Width  int
	Height int
	Givens grid
	Cages  []Cage
}

// BuildPrintable decodes a Ripple Effect save into its givens and cages.
func BuildPrintable(save []byte) (pdfexport.Printable, error) {
	var exported Save
	if ok, err := pdfexport.DecodeSave(save, &exported, "ripple effect"); !ok || err != nil {
		return nil, err
	}
	if exported.Width <= 0 || exported.Height <= 0 {
		return nil, nil
	}

	givens, err := parseGrid(exported.Givens, exported.Width, exported.Height)
	if err != nil {
		return nil, err
	}
	return &printData{
		Width:  exported.Width,
		Height: exported.Height,
		Givens: givens,
		Cages:  exported.Cages,
	}, nil
}

func (data *printData) RenderPDFBody(pdf *fpdf.Fpdf) error {
	renderRippleEffectPage(pdf, data)
	return nil
}

func renderRippleEffectPage(pdf *fpdf.Fpdf, data *printData) {
	if data == nil || data.Width <= 0 || data.Height <= 0 {
		return
	}

	pageW, pageH := pdf.GetPageSize()
	pageNo := pdf.PageNo()
	body := pdfexport.PuzzleBodyRect(pageW, pageH, pageNo)
	rules := []string{"Each cage uses 1..n once; equal digits must be at least their value apart in rows and columns."}
	ruleLines := pdfexport.InstructionLineCount(pdf, body.W, rules)
	area := pdfexport.PuzzleBoardRect(pageW, pageH, pageNo, ruleLines)
	cellSize := pdfexport.FitCompactCellSize(data.Width, data.Height, area)
	if cellSize <= 0 {
		return
	}

	blockW := float64(data.Width) * cellSize
	blockH := float64(data.Height) * cellSize
	startX, startY := pdfexport.CenteredOrigin(area, data.Width, data.Height, cellSize)

	cageGrid := make([][]int, data.Height)
	for y := 0; y < data.Height; y++ {
		cageGrid[y] = make([]int, data.Width)
		for x := 0; x < data.Width; x++ {
			cageGrid[y][x] = -1
		}
	}
	for cageIdx, cage := range data.Cages {
		for _, cell := range cage.Cells {
			if cell.X >= 0 && cell.X < data.Width && cell.Y >= 0 && cell.Y < data.Height {
				cageGrid[cell.Y][cell.X] = cageIdx
			}
		}
	}
	masks := buildBoundaryMasks(cageGrid)

	pdf.SetDrawColor(150, 150, 150)
	pdf.SetLineWidth(pdfexport.ThinGridLineMM)
	for y := 0; y <= data.Height; y++ {
		lineY := startY + float64(y)*cellSize
		pdf.Line(startX, lineY, startX+blockW, lineY)
	}
	for x := 0; x <= data.Width; x++ {
		lineX := startX + float64(x)*cellSize
		pdf.Line(lineX, startY, lineX, startY+blockH)
	}

	pdf.SetDrawColor(35, 35, 35)
	pdf.SetLineWidth(pdfexport.MajorGridLineMM)
	for y := 0; y < data.Height; y++ {
		for x := 0; x < data.Width; x++ {
			cellX := startX + float64(x)*cellSize
			cellY := startY + float64(y)*cellSize
			mask := masks[y][x]
			if mask.has(boundaryTop) {
				pdf.Line(cellX, cellY, cellX+cellSize, cellY)
			}
			if mask.has(boundaryLeft) {
				pdf.Line(cellX, cellY, cellX, cellY+cellSize)
			}
			if mask.has(boundaryRight) {
				pdf.Line(cellX+cellSize, cellY, cellX+cellSize, cellY+cellSize)
			}
			if mask.has(boundaryBottom) {
				pdf.Line(cellX, cellY+cellSize, cellX+cellSize, cellY+cellSize)
			}

			if data.Givens[y][x] == 0 {
				continue
			}
			drawRippleEffectGiven(pdf, cellX, cellY, cellSize, strconv.Itoa(data.Givens[y][x]))
		}
	}

	ruleY := pdfexport.InstructionY(startY+blockH, pageH, ruleLines)
	pdfexport.RenderInstructions(pdf, body.X, ruleY, body.W, rules)
}

func drawRippleEffectGiven(pdf *fpdf.Fpdf, x, y, cellSize float64, text string) {
	fontSize := pdfexport.ClampStandardCellFontSize(pdfexport.StandardCellFontSize(cellSize, 0.58))
	pdf.SetTextColor(pdfexport.PrimaryTextGray, pdfexport.PrimaryTextGray, pdfexport.PrimaryTextGray)
	pdf.SetFont(pdfexport.SansFontFamily, "B", fontSize)
	lineH := fontSize * 0.9
	pdf.SetXY(x, y+(cellSize-lineH)/2)
	pdf.CellFormat(cellSize, lineH, text, "", 0, "C", false, 0, "")
}
