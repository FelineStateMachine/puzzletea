package wordsearch

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type WordSearchMode struct {
	Width       int
	Height      int
	WordCount   int
	MinWordLen  int
	MaxWordLen  int
	AllowedDirs []Direction
}

func NewMode(width, height, wordCount, minLen, maxLen int, allowedDirs []Direction) WordSearchMode {
	return WordSearchMode{
		Width:       width,
		Height:      height,
		WordCount:   wordCount,
		MinWordLen:  minLen,
		MaxWordLen:  maxLen,
		AllowedDirs: allowedDirs,
	}
}

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then tunes it.
var eloBands = []WordSearchMode{
	NewMode(10, 10, 6, 3, 5, []Direction{Right, Down, DownRight}),
	NewMode(15, 15, 10, 4, 7, []Direction{Right, Down, DownRight, DownLeft, Left, Up}),
	NewMode(20, 20, 15, 5, 10, []Direction{Right, Down, DownRight, DownLeft, Left, Up, UpRight, UpLeft}),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Word Search",
	Description: "Find the hidden words in a letter grid.",
	Aliases:     []string{"words", "wordsearch", "ws"},
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1500,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
