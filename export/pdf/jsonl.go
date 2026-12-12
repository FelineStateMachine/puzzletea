package pdfexport

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

const (
	ExportSchemaV1 = "puzzletea.export.v1"
	ExportSchemaV2 = "puzzletea.export.v2"
)

type JSONLRecord struct {
	Schema string        `json:"schema"`
	Pack   JSONLPackMeta `json:"pack"`
	Puzzle JSONLPuzzle   `json:"puzzle"`
}

type JSONLPackMeta struct {
	Generated     string `json:"generated"`
	Version       string `json:"version"`
	Category      string `json:"category"`
	ModeSelection string `json:"mode_selection"`
	Count         int    `json:"count"`
	Seed          string `json:"seed"`
}

type JSONLPuzzle struct {
	Index                int             `json:"index"`
	Name                 string          `json:"name"`
	Game                 string          `json:"game"`
	Mode                 string          `json:"mode"`
	TargetDifficultyElo  *int            `json:"target_difficulty_elo,omitempty"`
	ActualDifficultyElo  *int            `json:"actual_difficulty_elo,omitempty"`
	DifficultyConfidence string          `json:"difficulty_confidence,omitempty"`
	Save                 json.RawMessage `json:"save"`
}

func ParseJSONLFiles(paths []string) ([]PackDocument, error) {
	docs := make([]PackDocument, 0, len(paths))
	for _, path := range paths {
		doc, err := ParseJSONLFile(path)
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func ParseJSONLFile(path string) (PackDocument, error) {
	f, err := openJSONL(path)
	if err != nil {
		return PackDocument{}, err
	}
	defer f.Close()
	return parseJSONLReader(path, f)
}

func ParseJSONLData(sourceName string, data []byte) (PackDocument, error) {
	return parseJSONLReader(sourceName, bytes.NewReader(data))
}

// ScanJSONLFile decodes every record of a .jsonl export, checking its
// schema, and hands each to visit with its 1-based line number. Blank
// lines are skipped; a file with no records is an error.
func ScanJSONLFile(path string, visit func(lineNo int, record JSONLRecord) error) error {
	f, err := openJSONL(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return scanJSONL(path, f, visit)
}

func openJSONL(path string) (*os.File, error) {
	if !strings.EqualFold(filepath.Ext(path), ".jsonl") {
		return nil, fmt.Errorf("%s: expected .jsonl input", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open input jsonl: %w", err)
	}
	return f, nil
}

func scanJSONL(path string, r io.Reader, visit func(lineNo int, record JSONLRecord) error) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	lineNo := 0
	seenAny := false
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		seenAny = true

		var record JSONLRecord
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			return fmt.Errorf("%s:%d: decode jsonl record: %w", path, lineNo, err)
		}
		if !IsSupportedExportSchema(record.Schema) {
			return fmt.Errorf("%s:%d: unsupported schema %q", path, lineNo, record.Schema)
		}
		if err := visit(lineNo, record); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read input jsonl: %w", err)
	}
	if !seenAny {
		return fmt.Errorf("%s: input jsonl is empty", path)
	}
	return nil
}

func ParseJSONLRecords(sourceName string, records []JSONLRecord) (PackDocument, error) {
	var b strings.Builder
	for _, record := range records {
		line, err := json.Marshal(record)
		if err != nil {
			return PackDocument{}, fmt.Errorf("encode jsonl record: %w", err)
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	return ParseJSONLData(sourceName, []byte(b.String()))
}

func parseJSONLReader(path string, r io.Reader) (PackDocument, error) {
	doc := PackDocument{SourcePath: path}
	doc.Metadata.SourceFileName = filepath.Base(path)
	puzzles := []Puzzle{}
	unsupportedCategories := []string{}

	err := scanJSONL(path, r, func(lineNo int, record JSONLRecord) error {
		category := strings.TrimSpace(record.Puzzle.Game)
		if category == "" {
			category = strings.TrimSpace(record.Pack.Category)
		}
		mode := strings.TrimSpace(record.Puzzle.Mode)
		if mode == "" {
			mode = strings.TrimSpace(record.Pack.ModeSelection)
		}

		p := Puzzle{
			SourcePath:          path,
			SourceFileName:      filepath.Base(path),
			Category:            category,
			ModeSelection:       mode,
			Name:                record.Puzzle.Name,
			Index:               record.Puzzle.Index,
			SaveData:            append([]byte(nil), record.Puzzle.Save...),
			TargetDifficultyElo: cloneInt(record.Puzzle.TargetDifficultyElo),
			ActualDifficultyElo: cloneInt(record.Puzzle.ActualDifficultyElo),
		}
		annotateJSONLDifficulty(&p, record.Puzzle)

		build, ok := LookupPrintBuilder(category)
		if !ok {
			if category != "" && !slices.Contains(unsupportedCategories, category) {
				unsupportedCategories = append(unsupportedCategories, category)
			}
			return nil
		}
		printable, err := build(p.SaveData)
		if err != nil {
			return fmt.Errorf("%s:%d: build printable puzzle: %w", path, lineNo, err)
		}
		if printable == nil {
			return nil
		}
		p.Printable = printable

		if doc.Metadata.GeneratedRaw == "" {
			doc.Metadata.GeneratedRaw = record.Pack.Generated
			doc.Metadata.Version = record.Pack.Version
			doc.Metadata.Count = record.Pack.Count
			doc.Metadata.Seed = record.Pack.Seed
			doc.Metadata.Category = strings.TrimSpace(p.Category)
			if doc.Metadata.Category == "" {
				doc.Metadata.Category = record.Pack.Category
			}
			doc.Metadata.ModeSelection = strings.TrimSpace(p.ModeSelection)
			if doc.Metadata.ModeSelection == "" {
				doc.Metadata.ModeSelection = record.Pack.ModeSelection
			}
		}

		puzzles = append(puzzles, p)
		return nil
	})
	if err != nil {
		return PackDocument{}, err
	}

	if len(puzzles) == 0 {
		if len(unsupportedCategories) > 0 {
			return PackDocument{}, fmt.Errorf("%s: no printable puzzles found; unsupported categories: %s", path, strings.Join(unsupportedCategories, ", "))
		}
		return PackDocument{}, fmt.Errorf("%s: no printable puzzles found", path)
	}
	if doc.Metadata.Count == 0 {
		doc.Metadata.Count = len(puzzles)
	}
	doc.Puzzles = puzzles
	return doc, nil
}

func IsSupportedExportSchema(schema string) bool {
	switch schema {
	case ExportSchemaV1, ExportSchemaV2:
		return true
	default:
		return false
	}
}

func annotateJSONLDifficulty(p *Puzzle, puzzle JSONLPuzzle) {
	if puzzle.ActualDifficultyElo != nil {
		elo := difficulty.Elo(*puzzle.ActualDifficultyElo)
		p.DifficultyScore = difficulty.Score01(elo)
		p.DifficultyConfidence = parseDifficultyConfidence(puzzle.DifficultyConfidence)
		p.DifficultySource = "actual-elo"
		return
	}
	if puzzle.TargetDifficultyElo != nil {
		elo := difficulty.Elo(*puzzle.TargetDifficultyElo)
		p.DifficultyScore = difficulty.Score01(elo)
		p.DifficultyConfidence = parseDifficultyConfidence(puzzle.DifficultyConfidence)
		p.DifficultySource = "target-elo"
	}
}

func parseDifficultyConfidence(raw string) DifficultyConfidence {
	switch difficulty.Confidence(strings.ToLower(strings.TrimSpace(raw))) {
	case difficulty.ConfidenceLow:
		return DifficultyConfidenceLow
	case difficulty.ConfidenceMedium:
		return DifficultyConfidenceMedium
	case difficulty.ConfidenceHigh:
		return DifficultyConfidenceHigh
	default:
		return DifficultyConfidenceMedium
	}
}

func cloneInt(value *int) *int {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}
