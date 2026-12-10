package shikaku

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type ShikakuMode struct {
	Width       int
	Height      int
	MaxRectSize int
}

func NewMode(width, height, maxRectSize int) ShikakuMode {
	return ShikakuMode{
		Width:       width,
		Height:      height,
		MaxRectSize: maxRectSize,
	}
}

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then tunes it.
var eloBands = []ShikakuMode{
	NewMode(5, 5, 5),
	NewMode(7, 7, 8),
	NewMode(8, 8, 12),
	NewMode(10, 10, 15),
	NewMode(12, 12, 20),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Shikaku",
	Description: "Divide the grid into rectangles with set sizes.",
	Aliases:     []string{"rectangles"},
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1400,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
