package fillomino

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type Mode struct {
	Size       int
	MaxRegion  int
	GivenRatio float64
}

func NewMode(size, maxRegion int, givenRatio float64) Mode {
	return Mode{
		Size:       size,
		MaxRegion:  maxRegion,
		GivenRatio: givenRatio,
	}
}

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then tunes it.
var eloBands = []Mode{
	NewMode(5, 5, 0.70),
	NewMode(6, 6, 0.66),
	NewMode(8, 7, 0.60),
	NewMode(10, 8, 0.56),
	NewMode(12, 9, 0.52),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Fillomino",
	Description: "Grow the numbered regions to their exact sizes.",
	Aliases:     []string{"polyomino", "regions"},
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1300,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
