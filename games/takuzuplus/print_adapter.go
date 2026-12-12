package takuzuplus

import (
	pdfexport "github.com/FelineStateMachine/puzzletea/export/pdf"
	"github.com/FelineStateMachine/puzzletea/games/takuzu"
)

var takuzuPlusRules = []string{
	"No three equal adjacent in any row or column.",
	"Rows/columns have equal 0s and 1s, and all rows/columns are unique.",
	"= means same; x means different.",
}

// BuildPrintable decodes a Takuzu+ save into a Takuzu grid with its
// relation clues.
func BuildPrintable(save []byte) (pdfexport.Printable, error) {
	var exported takuzu.Save
	if ok, err := pdfexport.DecodeSave(save, &exported, "takuzu+"); !ok || err != nil {
		return nil, err
	}
	size := exported.Size
	if size <= 0 {
		return nil, nil
	}
	return &takuzu.PrintData{
		Size:                size,
		Givens:              takuzu.PrintGivens(size, exported.State, exported.Provided),
		HorizontalRelations: printRelations(exported.HorizontalRelations, size, size-1),
		VerticalRelations:   printRelations(exported.VerticalRelations, size-1, size),
		Rules:               takuzuPlusRules,
	}, nil
}

// printRelations keeps the "=" and "x" clues of a rows x cols relation grid.
func printRelations(raw string, rows, cols int) [][]string {
	lines := pdfexport.SplitLines(raw)
	relations := make([][]string, max(rows, 0))
	for y := range relations {
		relations[y] = make([]string, max(cols, 0))
		if y >= len(lines) {
			continue
		}
		for x, r := range []rune(lines[y]) {
			if x < cols && (r == '=' || r == 'x') {
				relations[y][x] = string(r)
			}
		}
	}
	return relations
}
