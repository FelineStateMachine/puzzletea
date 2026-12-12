package sudoku

import "testing"

func buildPrintData(t *testing.T, save string) *printData {
	t.Helper()
	printable, err := BuildPrintable([]byte(save))
	if err != nil {
		t.Fatal(err)
	}
	data, ok := printable.(*printData)
	if !ok || data == nil {
		t.Fatalf("printable = %#v, want *printData", printable)
	}
	return data
}

func TestBuildPrintableSudoku(t *testing.T) {
	data := buildPrintData(t, `{"provided":[{"x":0,"y":0,"v":5},{"x":9,"y":0,"v":5},{"x":1,"y":0,"v":10}]}`)
	if got, want := data.Givens[0][0], 5; got != want {
		t.Fatalf("givens[0][0] = %d, want %d", got, want)
	}
	if got := data.Givens[0][1]; got != 0 {
		t.Fatalf("givens[0][1] = %d, want 0", got)
	}
}
