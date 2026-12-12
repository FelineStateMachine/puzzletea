package sudokurgb

import (
	pdfexport "github.com/FelineStateMachine/puzzletea/export/pdf"
	"github.com/FelineStateMachine/puzzletea/games/sudoku"
)

// BuildPrintable decodes a Sudoku RGB save into a printable Sudoku board
// with the RGB rules.
func BuildPrintable(save []byte) (pdfexport.Printable, error) {
	return sudoku.BuildBoardPrintable(save, "sudoku rgb", valueCount, []string{
		"Fill rows, columns, and 3x3 boxes with three 1s, three 2s, and three 3s",
	})
}
