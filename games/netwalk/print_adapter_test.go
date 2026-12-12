package netwalk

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

func TestBuildPrintableNetwalk(t *testing.T) {
	data := buildPrintData(t, `{"size":2,"masks":"24\n18","initial_rotations":"01\n23","kinds":"S.\n.."}`)
	if data.RootX != 0 || data.RootY != 0 {
		t.Fatalf("root = (%d,%d), want (0,0)", data.RootX, data.RootY)
	}
	if got, want := data.Rotations[1][1], uint8(3); got != want {
		t.Fatalf("rotation[1][1] = %d, want %d", got, want)
	}
	if _, err := BuildPrintable([]byte(`{"size":2,"masks":"24\n18","initial_rotations":"01\n23","kinds":"..\n.."}`)); err == nil {
		t.Fatal("expected error for a save without a root")
	}
}
