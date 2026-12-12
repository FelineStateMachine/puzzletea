package rippleeffect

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

func TestBuildPrintableRippleEffect(t *testing.T) {
	data := buildPrintData(t, `{"width":3,"height":3,"givens":"1 . 1\n. 1 3\n3 . .","cages":[{"size":2,"cells":[{"x":0,"y":0},{"x":1,"y":0}]},{"size":1,"cells":[{"x":2,"y":0}]},{"size":3,"cells":[{"x":0,"y":1},{"x":0,"y":2},{"x":1,"y":2}]},{"size":3,"cells":[{"x":1,"y":1},{"x":2,"y":1},{"x":2,"y":2}]}]}`)
	if got, want := data.Width, 3; got != want {
		t.Fatalf("width = %d, want %d", got, want)
	}
	if got, want := len(data.Cages), 4; got != want {
		t.Fatalf("cage count = %d, want %d", got, want)
	}
	if got, want := data.Givens[0][0], 1; got != want {
		t.Fatalf("givens[0][0] = %d, want %d", got, want)
	}
	if got := data.Givens[2][1]; got != 0 {
		t.Fatalf("givens[2][1] = %d, want 0", got)
	}
}
