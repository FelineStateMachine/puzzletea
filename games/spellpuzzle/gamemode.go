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
	// MaxBonusWords caps how many extra words the bank may spell. Zero means
	// no cap.
	MaxBonusWords int
}

func NewMode(bankSize, boardWords, minBonusWords int) SpellPuzzleMode {
	return SpellPuzzleMode{
		BankSize:       bankSize,
		BoardWordCount: boardWords,
		MinBonusWords:  minBonusWords,
	}
}

// eloBand holds generator parameters for one equal-width Elo band. Each band
// fixes the bank size; the target's position inside the band picks the board
// word count and the bonus word window between the band's low and high ends.
type eloBand struct {
	BankSize   int
	BoardWords [2]int
	BonusWords [2]int
}

// eloBands lists the bands easiest first. spawnElo picks the band for the
// target Elo, then tunes it with spellPuzzleModeForElo.
var eloBands = []eloBand{
	{BankSize: 5, BoardWords: [2]int{3, 5}, BonusWords: [2]int{0, 10}},
	{BankSize: 6, BoardWords: [2]int{3, 6}, BonusWords: [2]int{4, 20}},
	{BankSize: 7, BoardWords: [2]int{4, 7}, BonusWords: [2]int{10, 50}},
	{BankSize: 8, BoardWords: [2]int{5, 8}, BonusWords: [2]int{30, 120}},
	{BankSize: 9, BoardWords: [2]int{6, 9}, BonusWords: [2]int{80, 400}},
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
