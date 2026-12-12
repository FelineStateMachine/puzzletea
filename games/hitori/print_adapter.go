package hitori

import (
	"strconv"
	"strings"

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
	page, ok := pdfexport.LayoutGridPage(pdf, data.Size, data.Size, []string{"Shade duplicates; shaded cells cannot touch orthogonally; unshaded cells stay connected."}, pdfexport.FitCompactCellSize)
	if !ok {
		return nil
	}
	page.DrawCompactGrid(pdf)
	for y, row := range data.Numbers {
		for x, text := range row {
			if text = strings.TrimSpace(text); text != "." && x < data.Size && y < data.Size {
				page.DrawCellText(pdf, x, y, text, 0.58)
			}
		}
	}
	page.RenderRules(pdf)
	return nil
}
