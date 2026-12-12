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
	page, ok := pdfexport.LayoutGridPage(pdf, data.Width, data.Height, []string{"Each connected region must contain exactly the number shown in its cells."}, pdfexport.FitCompactCellSize)
	if !ok {
		return nil
	}
	page.DrawCompactGrid(pdf)
	for y, row := range data.Givens {
		for x, value := range row {
			if value > 0 && x < data.Width && y < data.Height {
				page.DrawCellText(pdf, x, y, strconv.Itoa(value), 0.58)
			}
		}
	}
	page.RenderRules(pdf)
	return nil
}
