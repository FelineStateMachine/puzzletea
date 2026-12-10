package hashiwokakero

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type HashiMode struct {
	Width      int
	Height     int
	MinIslands int
	MaxIslands int
}

func NewMode(width, height, minIslands, maxIslands int) HashiMode {
	return HashiMode{
		Width:      width,
		Height:     height,
		MinIslands: minIslands,
		MaxIslands: maxIslands,
	}
}

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then tunes it.
var eloBands = []HashiMode{
	NewMode(7, 7, 8, 10),
	NewMode(7, 7, 12, 15),
	NewMode(7, 7, 17, 20),
	NewMode(9, 9, 12, 16),
	NewMode(9, 9, 20, 24),
	NewMode(9, 9, 28, 32),
	NewMode(11, 11, 18, 24),
	NewMode(11, 11, 30, 36),
	NewMode(11, 11, 42, 48),
	NewMode(13, 13, 25, 34),
	NewMode(13, 13, 42, 51),
	NewMode(13, 13, 59, 68),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Hashiwokakero",
	Description: "Connect the islands with bridges.",
	Aliases:     []string{"hashi", "bridges"},
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1300,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
