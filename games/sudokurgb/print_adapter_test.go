package sudokurgb

import (
	"testing"

	"github.com/FelineStateMachine/puzzletea/games/sudoku"
)

func buildPrintData(t *testing.T, save string) *sudoku.PrintData {
	t.Helper()
	printable, err := BuildPrintable([]byte(save))
	if err != nil {
		t.Fatal(err)
	}
	data, ok := printable.(*sudoku.PrintData)
	if !ok || data == nil {
		t.Fatalf("printable = %#v, want *sudoku.PrintData", printable)
	}
	return data
}

func TestBuildPrintableSudokuRGBDropsOutOfRangeValues(t *testing.T) {
	data := buildPrintData(t, `{"provided":[{"x":0,"y":0,"v":1},{"x":1,"y":0,"v":4},{"x":2,"y":0,"v":3}]}`)
	if got, want := data.Givens[0][0], 1; got != want {
		t.Fatalf("givens[0][0] = %d, want %d", got, want)
	}
	if got := data.Givens[0][1]; got != 0 {
		t.Fatalf("givens[0][1] = %d, want 0", got)
	}
	if got, want := data.Givens[0][2], 3; got != want {
		t.Fatalf("givens[0][2] = %d, want %d", got, want)
	}
}
