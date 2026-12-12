package shikaku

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

func TestBuildPrintableShikakuDuplicateCluesUseLatest(t *testing.T) {
	data := buildPrintData(t, `{"width":3,"height":3,"clues":[{"x":1,"y":1,"value":2},{"x":1,"y":1,"value":5},{"x":2,"y":0,"value":4}]}`)
	if got, want := data.Clues[1][1], 5; got != want {
		t.Fatalf("row 1 col 1 = %d, want %d", got, want)
	}
	if got, want := data.Clues[0][2], 4; got != want {
		t.Fatalf("row 0 col 2 = %d, want %d", got, want)
	}
}
