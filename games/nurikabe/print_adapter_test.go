package nurikabe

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

func TestBuildPrintableNurikabe(t *testing.T) {
	data := buildPrintData(t, `{"width":2,"height":2,"clues":"1,0\n0,2","marks":"??\n??"}`)
	if got, want := data.Clues[1][1], 2; got != want {
		t.Fatalf("clues[1][1] = %d, want %d", got, want)
	}
}
