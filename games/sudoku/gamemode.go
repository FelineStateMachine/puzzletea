package sudoku

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Sudoku",
	Description: "Fill the 9x9 grid following sudoku rules.",
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1800,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
