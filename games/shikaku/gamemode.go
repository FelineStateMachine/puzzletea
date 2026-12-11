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

var eloBands = []ShikakuMode{
	NewMode(5, 5, 8),
	NewMode(6, 6, 8),
	NewMode(7, 7, 10),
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
