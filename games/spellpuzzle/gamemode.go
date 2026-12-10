package spellpuzzle

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type SpellPuzzleMode struct {
	BankSize       int
	BoardWordCount int
	MinBonusWords  int
}

func NewMode(bankSize, boardWords, minBonusWords int) SpellPuzzleMode {
	return SpellPuzzleMode{
		BankSize:       bankSize,
		BoardWordCount: boardWords,
		MinBonusWords:  minBonusWords,
	}
}

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then tunes it.
var eloBands = []SpellPuzzleMode{
	NewMode(6, 4, 3),
	NewMode(7, 6, 4),
	NewMode(8, 8, 6),
	NewMode(9, 9, 8),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Spell Puzzle",
	Description: "Connect letters to fill a crossword with bonus anagrams.",
	Aliases:     []string{"spell", "spellpuzzle"},
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1500,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
