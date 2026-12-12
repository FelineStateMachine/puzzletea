package wordsearch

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

func TestBuildPrintableWordSearch(t *testing.T) {
	data := buildPrintData(t, `{"width":3,"height":3,"grid":"abc\ndef\nghi","words":[{"text":"ace"},{"text":" "},{"text":"fig"}]}`)
	if got, want := data.Words, []string{"ACE", "FIG"}; len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("words = %v, want %v", got, want)
	}
	if got, want := data.Grid[1][1], "E"; got != want {
		t.Fatalf("grid[1][1] = %q, want %q", got, want)
	}
}
