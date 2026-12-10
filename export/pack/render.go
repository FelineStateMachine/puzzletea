package packexport

import (
	"fmt"
	"strings"
	"time"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/export/pdf"
	"github.com/FelineStateMachine/puzzletea/internal/legacypreset"
)

type RenderOptions struct {
	Title       string
	Header      string
	Advert      string
	Volume      int
	SheetLayout string
	ShuffleSeed string
	GeneratedAt time.Time
}

func BuildRenderConfig(options RenderOptions, _ []pdfexport.PackDocument) (pdfexport.RenderConfig, error) {
	if options.Volume < 1 {
		return pdfexport.RenderConfig{}, fmt.Errorf("volume must be >= 1")
	}

	layout, err := parseSheetLayout(options.SheetLayout)
	if err != nil {
		return pdfexport.RenderConfig{}, err
	}

	subtitle := strings.TrimSpace(options.Title)
	if subtitle == "" {
		subtitle = "PuzzleTea Mixed Puzzle Pack"
	}

	cfg := pdfexport.RenderConfig{
		CoverSubtitle: subtitle,
		HeaderText:    strings.TrimSpace(options.Header),
		VolumeNumber:  options.Volume,
		AdvertText:    strings.TrimSpace(options.Advert),
		GeneratedAt:   options.GeneratedAt,
		ShuffleSeed:   strings.TrimSpace(options.ShuffleSeed),
		SheetLayout:   layout,
	}
	if cfg.AdvertText == "" {
		cfg.AdvertText = DefaultAdvert
	}
	return cfg, nil
}

// AnnotatePuzzlesForPrint fills a difficulty score for puzzles that carry no
// Elo, such as JSONL written before every puzzle had one. Records named after
// a retired difficulty preset get that preset's Elo.
func AnnotatePuzzlesForPrint(puzzles []pdfexport.Puzzle) {
	for i := range puzzles {
		if puzzles[i].ActualDifficultyElo != nil || puzzles[i].TargetDifficultyElo != nil {
			continue
		}
		if elo, ok := legacypreset.Elo(puzzles[i].Category, puzzles[i].ModeSelection); ok {
			puzzles[i].DifficultyScore = difficulty.Score01(elo)
			puzzles[i].DifficultyConfidence = pdfexport.DifficultyConfidenceHigh
			puzzles[i].DifficultySource = "legacy preset Elo"
			continue
		}
		puzzles[i].DifficultyScore = 0.5
		puzzles[i].DifficultyConfidence = pdfexport.DifficultyConfidenceMedium
		puzzles[i].DifficultySource = "no Elo fallback"
	}
}

func parseSheetLayout(raw string) (pdfexport.SheetLayout, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "half-letter":
		return pdfexport.SheetLayoutHalfLetter, nil
	case "duplex-booklet":
		return pdfexport.SheetLayoutDuplexBooklet, nil
	default:
		return pdfexport.SheetLayoutHalfLetter, fmt.Errorf("--sheet-layout must be half-letter or duplex-booklet")
	}
}
