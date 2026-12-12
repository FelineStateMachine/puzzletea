package hitori

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"codeberg.org/go-pdf/fpdf"
	pdfexport "github.com/FelineStateMachine/puzzletea/export/pdf"
)

type printData struct {
	Size    int
	Numbers [][]string
}

// BuildPrintable decodes a Hitori save into its printable number grid.
func BuildPrintable(save []byte) (pdfexport.Printable, error) {
	var exported Save
	if ok, err := pdfexport.DecodeSave(save, &exported, "hitori"); !ok || err != nil {
		return nil, err
	}

	var rows grid
	if numbers := strings.TrimSpace(exported.Numbers); numbers != "" {
		rows = newGrid(state(numbers))
	}
	size := exported.Size
	if size <= 0 {
		size = len(rows)
	}
	if size <= 0 {
		return nil, nil
	}

	numbers := make([][]string, size)
	for y := range numbers {
		numbers[y] = make([]string, size)
		for x := 0; y < len(rows) && x < size && x < len(rows[y]); x++ {
			numbers[y][x] = printRune(rows[y][x])
		}
	}
	return &printData{Size: size, Numbers: numbers}, nil
}

func printRune(r rune) string {
	switch {
	case r == '.':
		return ""
	case r >= '0' && r <= '9':
		return string(r)
	default:
		if value := int(r - '0'); value >= 10 && value <= 35 {
			return strconv.Itoa(value)
		}
		return string(r)
	}
}

func (data *printData) RenderPDFBody(pdf *fpdf.Fpdf) error {
	renderHitoriPage(pdf, data)
	return nil
}

func renderHitoriPage(pdf *fpdf.Fpdf, data *printData) {
	if data == nil || data.Size <= 0 {
		return
	}

	size := data.Size
	pageW, pageH := pdf.GetPageSize()
	pageNo := pdf.PageNo()
	body := pdfexport.PuzzleBodyRect(pageW, pageH, pageNo)
	rules := []string{"Shade duplicates; shaded cells cannot touch orthogonally; unshaded cells stay connected."}
	ruleLines := pdfexport.InstructionLineCount(pdf, body.W, rules)
	area := pdfexport.PuzzleBoardRect(pageW, pageH, pageNo, ruleLines)
	cellSize := pdfexport.FitCompactCellSize(size, size, area)
	if cellSize <= 0 {
		return
	}

	blockW := float64(size) * cellSize
	blockH := float64(size) * cellSize
	startX, startY := pdfexport.CenteredOrigin(area, size, size, cellSize)

	pdf.SetDrawColor(55, 55, 55)
	pdf.SetLineWidth(pdfexport.ThinGridLineMM)
	for y := range size {
		for x := range size {
			cellX := startX + float64(x)*cellSize
			cellY := startY + float64(y)*cellSize
			pdf.Rect(cellX, cellY, cellSize, cellSize, "D")

			text := ""
			if y < len(data.Numbers) && x < len(data.Numbers[y]) {
				text = strings.TrimSpace(data.Numbers[y][x])
			}
			if text == "" || text == "." {
				continue
			}
			drawHitoriCellNumber(pdf, cellX, cellY, cellSize, text)
		}
	}

	pdf.SetDrawColor(35, 35, 35)
	pdf.SetLineWidth(pdfexport.OuterBorderLineMM)
	pdf.Rect(startX, startY, blockW, blockH, "D")

	ruleY := pdfexport.InstructionY(startY+blockH, pageH, ruleLines)
	pdfexport.RenderInstructions(pdf, body.X, ruleY, body.W, rules)
}

func drawHitoriCellNumber(pdf *fpdf.Fpdf, x, y, cellSize float64, text string) {
	fontSize := pdfexport.StandardCellFontSize(cellSize, 0.58)
	runeCount := utf8.RuneCountInString(text)
	switch {
	case runeCount >= 3:
		fontSize *= 0.7
	case runeCount == 2:
		fontSize *= 0.82
	}
	fontSize = pdfexport.ClampStandardCellFontSize(fontSize)

	pdf.SetTextColor(pdfexport.PrimaryTextGray, pdfexport.PrimaryTextGray, pdfexport.PrimaryTextGray)
	pdf.SetFont(pdfexport.SansFontFamily, "B", fontSize)
	lineH := fontSize * 0.92
	pdf.SetXY(x, y+(cellSize-lineH)/2)
	pdf.CellFormat(cellSize, lineH, text, "", 0, "C", false, 0, "")
}
