package nurikabe

import (
	"strconv"

	"codeberg.org/go-pdf/fpdf"
	pdfexport "github.com/FelineStateMachine/puzzletea/export/pdf"
)

type printData struct {
	Width  int
	Height int
	Clues  clueGrid
}

// BuildPrintable decodes a Nurikabe save into its printable clue grid.
func BuildPrintable(save []byte) (pdfexport.Printable, error) {
	var exported Save
	if ok, err := pdfexport.DecodeSave(save, &exported, "nurikabe"); !ok || err != nil {
		return nil, err
	}
	if exported.Width <= 0 || exported.Height <= 0 {
		return nil, nil
	}

	clues, err := parseClues(exported.Clues, exported.Width, exported.Height)
	if err != nil {
		return nil, err
	}
	return &printData{Width: exported.Width, Height: exported.Height, Clues: clues}, nil
}

func (data *printData) RenderPDFBody(pdf *fpdf.Fpdf) error {
	page, ok := pdfexport.LayoutGridPage(pdf, data.Width, data.Height, []string{"Expand each numbered island to its size; connect all sea cells into one wall."}, pdfexport.FitCompactCellSize)
	if !ok {
		return nil
	}
	page.DrawCompactGrid(pdf)
	for y, row := range data.Clues {
		for x, value := range row {
			if value > 0 && x < data.Width && y < data.Height {
				page.DrawCellText(pdf, x, y, strconv.Itoa(value), 0.58)
			}
		}
	}
	page.RenderRules(pdf)
	return nil
}
