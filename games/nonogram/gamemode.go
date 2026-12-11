package nonogram

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type NonogramMode struct {
	Width, Height int
	Density       float64 // target fill percentage, 0.0–1.0
}

func NewMode(width, height int, density float64) NonogramMode {
	return NonogramMode{
		Width:   width,
		Height:  height,
		Density: density,
	}
}

var eloBands = []NonogramMode{
	NewMode(5, 5, 0.70),
	NewMode(6, 6, 0.70),
	NewMode(7, 7, 0.70),
	NewMode(8, 8, 0.70),
	NewMode(10, 10, 0.70),
	NewMode(11, 11, 0.70),
	NewMode(12, 12, 0.70),
	NewMode(14, 14, 0.70),
	NewMode(15, 15, 0.70),
	NewMode(17, 17, 0.70),
	NewMode(19, 19, 0.70),
	NewMode(20, 20, 0.70),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Nonogram",
	Description: "Fill the cells to match tomographic hints.",
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1600,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
