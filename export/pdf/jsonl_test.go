package pdfexport

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"codeberg.org/go-pdf/fpdf"
)

func TestParseJSONLFileRejectsNonJSONLExtension(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pack.md")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := ParseJSONLFile(path)
	if err == nil {
		t.Fatal("expected extension validation error")
	}
	if !strings.Contains(err.Error(), "expected .jsonl input") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseJSONLFileRejectsFilesWithoutPrintablePuzzles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lights.jsonl")
	record := JSONLRecord{
		Schema: ExportSchemaV1,
		Pack: JSONLPackMeta{
			Generated:     "2026-02-22T10:00:00Z",
			Version:       "v-test",
			Category:      "Lights Out",
			ModeSelection: "Standard",
			Count:         1,
		},
		Puzzle: JSONLPuzzle{
			Index: 1,
			Name:  "glow-shore",
			Game:  "Lights Out",
			Mode:  "Standard",
			Save:  json.RawMessage(`{"size":5}`),
		},
	}
	writeSingleJSONLRecord(t, path, record)

	_, err := ParseJSONLFile(path)
	if err == nil {
		t.Fatal("expected no-printable-puzzles error")
	}
	if !strings.Contains(err.Error(), "no printable puzzles found") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(err.Error(), "Lights Out") {
		t.Fatalf("expected unsupported category in error, got: %v", err)
	}
}

func TestParseJSONLFileAttachesPrintableFromSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sudoku.jsonl")
	save := `{"provided":[{"x":0,"y":0,"v":5}]}`
	writeSingleJSONLRecord(t, path, JSONLRecord{
		Schema: ExportSchemaV1,
		Pack:   JSONLPackMeta{Generated: "2026-02-22T10:00:00Z", Category: "Sudoku", Count: 1},
		Puzzle: JSONLPuzzle{Index: 1, Name: "lone-five", Game: "sudoku", Save: json.RawMessage(save)},
	})

	doc, err := ParseJSONLFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(doc.Puzzles), 1; got != want {
		t.Fatalf("puzzles = %d, want %d", got, want)
	}
	printable, ok := doc.Puzzles[0].Printable.(testPrintable)
	if !ok {
		t.Fatalf("printable = %T, want testPrintable", doc.Puzzles[0].Printable)
	}
	if got := string(printable.save); got != save {
		t.Fatalf("printable save = %s, want %s", got, save)
	}
}

func TestParseJSONLFileMetadataFromFirstPrintableRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed.jsonl")

	records := []JSONLRecord{
		{
			Schema: ExportSchemaV1,
			Pack: JSONLPackMeta{
				Generated:     "2026-02-22T10:00:00Z",
				Version:       "v-test",
				Category:      "Lights Out",
				ModeSelection: "Standard",
				Count:         2,
				Seed:          "seed-unsupported",
			},
			Puzzle: JSONLPuzzle{
				Index: 1,
				Name:  "glow-shore",
				Game:  "Lights Out",
				Mode:  "Standard",
				Save:  json.RawMessage(`{"size":5}`),
			},
		},
		{
			Schema: ExportSchemaV1,
			Pack: JSONLPackMeta{
				Generated:     "2026-02-22T10:00:00Z",
				Version:       "v-test",
				Category:      "Sudoku",
				ModeSelection: "Easy",
				Count:         2,
				Seed:          "seed-supported",
			},
			Puzzle: JSONLPuzzle{
				Index: 2,
				Name:  "moss-pine",
				Game:  "Sudoku",
				Mode:  "Easy",
				Save:  json.RawMessage(`{"provided":[{"x":0,"y":0,"v":5}]}`),
			},
		},
	}

	var lines []byte
	for _, record := range records {
		line, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, line...)
		lines = append(lines, '\n')
	}
	if err := os.WriteFile(path, lines, 0o644); err != nil {
		t.Fatal(err)
	}

	doc, err := ParseJSONLFile(path)
	if err != nil {
		t.Fatalf("expected parse success, got: %v", err)
	}
	if got, want := len(doc.Puzzles), 1; got != want {
		t.Fatalf("puzzles = %d, want %d", got, want)
	}
	if got, want := doc.Metadata.Category, "Sudoku"; got != want {
		t.Fatalf("metadata category = %q, want %q", got, want)
	}
	if got, want := doc.Metadata.ModeSelection, "Easy"; got != want {
		t.Fatalf("metadata mode = %q, want %q", got, want)
	}
	if got, want := doc.Metadata.Seed, "seed-supported"; got != want {
		t.Fatalf("metadata seed = %q, want %q", got, want)
	}
}

func writeSingleJSONLRecord(t *testing.T, path string, record JSONLRecord) {
	t.Helper()
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The game packages own their print builders, so these tests register a
// stand-in that keeps the raw save for every printable test game.
var testPrintableGames = []string{
	"Nonogram", "Takuzu", "Takuzu+", "Sudoku", "Sudoku RGB", "Fillomino",
	"Ripple Effect", "Word Search", "Nurikabe", "Shikaku", "Hashiwokakero",
}

type testPrintable struct {
	save []byte
}

func (testPrintable) RenderPDFBody(*fpdf.Fpdf) error { return nil }

func buildTestPrintable(save []byte) (Printable, error) {
	var decoded any
	if ok, err := DecodeSave(save, &decoded, "test"); !ok || err != nil {
		return nil, err
	}
	return testPrintable{save: append([]byte(nil), save...)}, nil
}

func init() {
	for _, game := range testPrintableGames {
		RegisterPrintBuilder(game, nil, buildTestPrintable)
	}
}
