package sudokurgb

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Sudoku RGB",
	Description: "Fill the board with RGB symbols so each row, column, and 3x3 box contains {1,1,1,2,2,2,3,3,3}. [1,2,3] maps to [▲,■,●]. Inspired by Sudoku Ripeto.",
	Aliases:     []string{"rgb sudoku", "ripeto", "sudoku ripeto"},
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1800,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
