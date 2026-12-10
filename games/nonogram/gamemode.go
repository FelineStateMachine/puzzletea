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

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then tunes it.
var eloBands = []NonogramMode{
	// 5x5
	NewMode(5, 5, 0.65),
	NewMode(5, 5, 0.50),
	NewMode(5, 5, 0.35),
	// 10x10
	NewMode(10, 10, 0.67),
	NewMode(10, 10, 0.52),
	NewMode(10, 10, 0.37),
	// 15x15
	NewMode(15, 15, 0.69),
	NewMode(15, 15, 0.54),
	// 20x20
	NewMode(20, 20, 0.71),
	NewMode(20, 20, 0.56),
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
