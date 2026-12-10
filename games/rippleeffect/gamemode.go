package rippleeffect

import (
	_ "embed"
	"math/rand/v2"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type Mode struct {
	Size       int
	MaxCage    int
	GivenRatio float64
	profile    generationProfile
}

func NewMode(size, maxCage int, givenRatio float64) Mode {
	return NewModeWithProfile(size, maxCage, givenRatio, defaultGenerationProfile(maxCage))
}

func NewModeWithProfile(size, maxCage int, givenRatio float64, profile generationProfile) Mode {
	return Mode{
		Size:       size,
		MaxCage:    maxCage,
		GivenRatio: givenRatio,
		profile:    profile,
	}
}

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then tunes it.
var eloBands = []Mode{
	NewModeWithProfile(
		5,
		3,
		0.69,
		generationProfile{
			cageWeights:       []int{0, 5, 6, 3},
			frontierSamples:   3,
			shapeBias:         shapeBiasCompact,
			minGivensByCage:   []int{0, 1, 1, 2},
			maxSingletonCages: -1,
		},
	),
	NewModeWithProfile(
		6,
		3,
		0.64,
		generationProfile{
			cageWeights:       []int{0, 3, 5, 4},
			frontierSamples:   3,
			shapeBias:         shapeBiasCompact,
			minGivensByCage:   []int{0, 1, 1, 2},
			maxSingletonCages: -1,
		},
	),
	NewModeWithProfile(
		7,
		4,
		0.50,
		generationProfile{
			cageWeights:       []int{0, 0, 3, 5, 4},
			frontierSamples:   2,
			shapeBias:         shapeBiasNeutral,
			minGivensByCage:   []int{0, 0, 0, 0, 0},
			maxSingletonCages: 1,
		},
	),
	NewModeWithProfile(
		8,
		4,
		0.46,
		generationProfile{
			cageWeights:       []int{0, 0, 1, 4, 5},
			frontierSamples:   3,
			shapeBias:         shapeBiasWinding,
			minGivensByCage:   []int{0, 0, 0, 0, 0},
			maxSingletonCages: 1,
		},
	),
	NewModeWithProfile(
		9,
		5,
		0.42,
		generationProfile{
			cageWeights:       []int{0, 0, 1, 2, 4, 5},
			frontierSamples:   4,
			shapeBias:         shapeBiasWinding,
			minGivensByCage:   []int{0, 0, 0, 0, 0, 0},
			maxSingletonCages: 1,
		},
	),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Ripple Effect",
	Description: "Fill the cages with sequential numbers without violating ripple distance.",
	Aliases:     []string{"ripple"},
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1500,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})

func (m Mode) generatePuzzleSeeded(rng *rand.Rand) (Puzzle, error) {
	return generatePuzzleSeededWithProfile(m.Size, m.Size, m.MaxCage, m.GivenRatio, m.profile.withDefaults(m.MaxCage), rng)
}
