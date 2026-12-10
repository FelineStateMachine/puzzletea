package lightsout

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type Mode struct {
	Width, Height int
}

func NewMode(w, h int) Mode {
	return Mode{
		Width:  w,
		Height: h,
	}
}

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then tunes it.
var eloBands = []Mode{
	NewMode(3, 3),
	NewMode(5, 5),
	NewMode(7, 7),
	NewMode(9, 9),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Lights Out",
	Description: "Turn the lights off.",
	Aliases:     []string{"lights"},
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 2000,
	Elo:        game.EloFunc(spawnElo),
})
