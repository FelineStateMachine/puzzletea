package hashiwokakero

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

func TestBuildPrintableHashiDropsOutOfBoundsIslands(t *testing.T) {
	data := buildPrintData(t, `{"width":7,"height":7,"islands":[{"x":0,"y":0,"required":3},{"x":6,"y":6,"required":2},{"x":9,"y":9,"required":5}]}`)
	if data.Width != 7 || data.Height != 7 {
		t.Fatalf("size = %dx%d, want 7x7", data.Width, data.Height)
	}
	if got, want := len(data.Islands), 2; got != want {
		t.Fatalf("island count = %d, want %d", got, want)
	}
	if got, want := data.Islands[0].Required, 3; got != want {
		t.Fatalf("island[0].required = %d, want %d", got, want)
	}
}
