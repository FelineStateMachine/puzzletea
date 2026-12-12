package shikaku

import (
	"strconv"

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
	page, ok := pdfexport.LayoutGridPage(pdf, data.Width, data.Height, []string{"Partition into rectangles where each clue equals its rectangle area."}, pdfexport.FitCompactCellSize)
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
