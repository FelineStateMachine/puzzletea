package takuzuplus

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type TakuzuPlusMode struct {
	Size      int
	Prefilled float64
	profile   relationProfile
}

func NewMode(size int, prefilled float64, profile relationProfile) TakuzuPlusMode {
	return TakuzuPlusMode{
		Size:      size,
		Prefilled: prefilled,
		profile:   profile,
	}
}

var modeProfiles = relationProfiles()

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then thins clues from
// the band's Prefilled density as the target rises through the band.
var eloBands = []TakuzuPlusMode{
	NewMode(6, 0.50, modeProfiles[0]),
	NewMode(8, 0.44, modeProfiles[1]),
	NewMode(8, 0.40, modeProfiles[2]),
	NewMode(10, 0.38, modeProfiles[3]),
	NewMode(10, 0.32, modeProfiles[4]),
	NewMode(12, 0.30, modeProfiles[5]),
	NewMode(14, 0.28, modeProfiles[6]),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Takuzu+",
	Description: "Fill the grid with ● and ○ using some relational clues. No 3 in a row.",
	Aliases:     []string{"takuzu plus", "binario+", "binario plus"},
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1600,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
