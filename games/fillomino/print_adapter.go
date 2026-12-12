package fillomino

import (
	"strconv"

	"codeberg.org/go-pdf/fpdf"
	pdfexport "github.com/FelineStateMachine/puzzletea/export/pdf"
	"github.com/FelineStateMachine/puzzletea/game"
)

type printData struct {
	Width  int
	Height int
	Givens grid
}

// BuildPrintable decodes a Fillomino save into its printable givens.
func BuildPrintable(save []byte) (pdfexport.Printable, error) {
	var exported Save
	if ok, err := pdfexport.DecodeSave(save, &exported, "fillomino"); !ok || err != nil {
		return nil, err
	}
	if exported.Width <= 0 || exported.Height <= 0 {
		return nil, nil
	}

	givens, err := parseGrid(exported.State, exported.Width, exported.Height)
	if err != nil {
		return nil, err
	}
	provided := game.DecodeMask(exported.Provided, exported.Width, exported.Height)
	for y := range givens {
		for x := range givens[y] {
			if !provided[y][x] {
				givens[y][x] = 0
			}
		}
	}
	return &printData{Width: exported.Width, Height: exported.Height, Givens: givens}, nil
}

func (data *printData) RenderPDFBody(pdf *fpdf.Fpdf) error {
	renderFillominoPage(pdf, data)
	return nil
}

func renderFillominoPage(pdf *fpdf.Fpdf, data *printData) {
	if data == nil || data.Width <= 0 || data.Height <= 0 {
		return
	}

	pageW, pageH := pdf.GetPageSize()
	pageNo := pdf.PageNo()
	body := pdfexport.PuzzleBodyRect(pageW, pageH, pageNo)
	rules := []string{"Each connected region must contain exactly the number shown in its cells."}
	ruleLines := pdfexport.InstructionLineCount(pdf, body.W, rules)
	area := pdfexport.PuzzleBoardRect(pageW, pageH, pageNo, ruleLines)
	cellSize := pdfexport.FitCompactCellSize(data.Width, data.Height, area)
	if cellSize <= 0 {
		return
	}

	blockW := float64(data.Width) * cellSize
	blockH := float64(data.Height) * cellSize
	startX, startY := pdfexport.CenteredOrigin(area, data.Width, data.Height, cellSize)

	pdf.SetDrawColor(60, 60, 60)
	pdf.SetLineWidth(pdfexport.ThinGridLineMM)
	for y := 0; y < data.Height; y++ {
		for x := 0; x < data.Width; x++ {
			cellX := startX + float64(x)*cellSize
			cellY := startY + float64(y)*cellSize
			pdf.Rect(cellX, cellY, cellSize, cellSize, "D")
			if data.Givens[y][x] == 0 {
				continue
			}
			drawFillominoGiven(pdf, cellX, cellY, cellSize, strconv.Itoa(data.Givens[y][x]))
		}
	}

	pdf.SetDrawColor(35, 35, 35)
	pdf.SetLineWidth(pdfexport.OuterBorderLineMM)
	pdf.Rect(startX, startY, blockW, blockH, "D")

	ruleY := pdfexport.InstructionY(startY+blockH, pageH, ruleLines)
	pdfexport.RenderInstructions(pdf, body.X, ruleY, body.W, rules)
}

func drawFillominoGiven(pdf *fpdf.Fpdf, x, y, cellSize float64, text string) {
	fontSize := pdfexport.ClampStandardCellFontSize(pdfexport.StandardCellFontSize(cellSize, 0.58))
	pdf.SetTextColor(pdfexport.PrimaryTextGray, pdfexport.PrimaryTextGray, pdfexport.PrimaryTextGray)
	pdf.SetFont(pdfexport.SansFontFamily, "B", fontSize)
	lineH := fontSize * 0.9
	pdf.SetXY(x, y+(cellSize-lineH)/2)
	pdf.CellFormat(cellSize, lineH, text, "", 0, "C", false, 0, "")
}
