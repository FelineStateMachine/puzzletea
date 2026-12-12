package fillomino

import "testing"

func TestImportRejectsEmptyProvidedCell(t *testing.T) {
	_, err := ImportModel([]byte(`{"width":2,"height":2,"state":". .\n. .","provided":"#.\n..","mode_title":"Test"}`))
	if err == nil {
		t.Fatal("expected import error")
	}
}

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

func TestBuildPrintableFillominoKeepsProvidedCells(t *testing.T) {
	data := buildPrintData(t, `{"width":3,"height":2,"state":"1 4 2\n. 3 .","provided":"#.#\n.#."}`)
	if data.Width != 3 || data.Height != 2 {
		t.Fatalf("size = %dx%d, want 3x2", data.Width, data.Height)
	}
	if got, want := data.Givens[0][0], 1; got != want {
		t.Fatalf("givens[0][0] = %d, want %d", got, want)
	}
	if got := data.Givens[0][1]; got != 0 {
		t.Fatalf("givens[0][1] = %d, want 0", got)
	}
	if got, want := data.Givens[1][1], 3; got != want {
		t.Fatalf("givens[1][1] = %d, want %d", got, want)
	}
}
