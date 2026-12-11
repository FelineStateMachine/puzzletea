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

var eloBands = []HashiMode{
	NewMode(7, 7, 3, 5),
	NewMode(7, 7, 5, 8),
	NewMode(7, 7, 8, 11),
	NewMode(9, 9, 8, 11),
	NewMode(9, 9, 11, 14),
	NewMode(9, 9, 14, 18),
	NewMode(11, 11, 16, 21),
	NewMode(11, 11, 22, 28),
	NewMode(11, 11, 30, 37),
	NewMode(13, 13, 34, 42),
	NewMode(13, 13, 46, 56),
	NewMode(13, 13, 62, 74),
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
