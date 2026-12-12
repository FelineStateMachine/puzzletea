package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/FelineStateMachine/puzzletea/export/pdf"
	"github.com/FelineStateMachine/puzzletea/registry"
	"github.com/spf13/cobra"
)

const (
	testRenderWidth  = 120
	testRenderHeight = 40
)

var testOutput string

type testInputRecord struct {
	lineNo int
	record pdfexport.JSONLRecord
}

var testCmd = &cobra.Command{
	Use:   "test <input.jsonl>",
	Short: "Render saved puzzle exports into an ANSI review artifact",
	Long:  "Parse a PuzzleTea export JSONL file, import each saved puzzle, and render the full board view in a stable ANSI text format for visual review.",
	Args:  cobra.ExactArgs(1),
	RunE:  runTest,
}

func init() {
	testCmd.Flags().StringVarP(&testOutput, "output", "o", "", "write rendered output to a file (defaults to stdout)")
}

func runTest(cmd *cobra.Command, args []string) error {
	applyTheme(flagTheme)

	records, err := loadTestRecords(args[0])
	if err != nil {
		return err
	}

	output, err := renderTestRecords(args[0], records)
	if err != nil {
		return err
	}

	return writeTestOutput(cmd.OutOrStdout(), testOutput, output)
}

func loadTestRecords(path string) ([]testInputRecord, error) {
	records := make([]testInputRecord, 0, 16)
	err := pdfexport.ScanJSONLFile(path, func(lineNo int, record pdfexport.JSONLRecord) error {
		records = append(records, testInputRecord{lineNo: lineNo, record: record})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return records, nil
}

func renderTestRecords(path string, records []testInputRecord) (string, error) {
	var b strings.Builder

	for _, item := range records {
		record := item.record
		gameType := strings.TrimSpace(record.Puzzle.Game)
		if gameType == "" {
			gameType = strings.TrimSpace(record.Pack.Category)
		}
		if gameType == "" {
			return "", fmt.Errorf("%s:%d: missing puzzle game/category", path, item.lineNo)
		}

		g, err := registry.Import(gameType, record.Puzzle.Save)
		if err != nil {
			return "", fmt.Errorf("%s:%d: import %q: %w", path, item.lineNo, gameType, err)
		}

		sized, _ := g.Update(tea.WindowSizeMsg{Width: testRenderWidth, Height: testRenderHeight})
		fmt.Fprintf(
			&b,
			"=== %s | %s | %s | #%d ===\n",
			gameType,
			testHeaderValue(record.Puzzle.Mode, record.Pack.ModeSelection),
			testHeaderValue(record.Puzzle.Name, "unnamed"),
			record.Puzzle.Index,
		)
		b.WriteString(sized.View())
		b.WriteString("\n\n")
	}

	return b.String(), nil
}

func testHeaderValue(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value != "" {
		return value
	}
	return fallback
}

func writeTestOutput(stdout io.Writer, path, content string) error {
	if strings.TrimSpace(path) == "" {
		_, err := io.WriteString(stdout, content)
		return err
	}

	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create output directory: %w", err)
		}
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write output file: %w", err)
	}
	return nil
}
