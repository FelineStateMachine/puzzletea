package nurikabe

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type NurikabeMode struct {
	Width         int
	Height        int
	ClueDensity   float64
	MaxIslandSize int

	islands islandProfile
	budget  generationBudget
}

func NewMode(width, height int, clueDensity float64, maxIslandSize int) NurikabeMode {
	return NurikabeMode{
		Width:         width,
		Height:        height,
		ClueDensity:   clueDensity,
		MaxIslandSize: maxIslandSize,
		islands:       defaultIslandProfile,
		budget:        defaultGenerationBudget,
	}
}

func newBandMode(band, width, height int, clueDensity float64, maxIslandSize int) NurikabeMode {
	mode := NewMode(width, height, clueDensity, maxIslandSize)
	mode.islands = bandIslandProfiles[band]
	mode.budget = bandGenerationBudgets[band]
	return mode
}

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then tunes it.
var eloBands = []NurikabeMode{
	newBandMode(0, 5, 5, 0.28, 5),
	newBandMode(1, 7, 7, 0.24, 7),
	newBandMode(2, 9, 9, 0.20, 9),
	newBandMode(3, 11, 11, 0.16, 11),
	newBandMode(4, 12, 12, 0.14, 12),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Nurikabe",
	Description: "Split the land while keeping one connected sea.",
	Aliases:     []string{"islands", "sea"},
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1400,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
