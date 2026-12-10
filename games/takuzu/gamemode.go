package takuzu

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type TakuzuMode struct {
	Size      int
	Prefilled float64
}

func NewMode(size int, prefilled float64) TakuzuMode {
	return TakuzuMode{
		Size:      size,
		Prefilled: prefilled,
	}
}

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then thins clues from
// the band's Prefilled density as the target rises through the band.
var eloBands = []TakuzuMode{
	NewMode(6, 0.50),
	NewMode(8, 0.44),
	NewMode(8, 0.40),
	NewMode(10, 0.38),
	NewMode(10, 0.32),
	NewMode(12, 0.30),
	NewMode(14, 0.28),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Takuzu",
	Description: "Fill the grid with ● and ○. No 3 in a row.",
	Aliases:     []string{"binairo", "binary"},
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1600,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
