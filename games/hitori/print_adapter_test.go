package hitori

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

func TestBuildPrintableHitoriCompactRuneEncoding(t *testing.T) {
	data := buildPrintData(t, `{"size":3,"numbers":"12:\n4..\n789"}`)
	if got, want := data.Numbers[0][2], "10"; got != want {
		t.Fatalf("row 0 col 2 = %q, want %q", got, want)
	}
	if got := data.Numbers[1][1]; got != "" {
		t.Fatalf("row 1 col 1 = %q, want empty", got)
	}
	if got, want := data.Numbers[2][2], "9"; got != want {
		t.Fatalf("row 2 col 2 = %q, want %q", got, want)
	}
}
