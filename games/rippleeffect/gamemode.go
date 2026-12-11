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
	Size          int
	MaxCage       int
	GivenRatio    float64
	MinGivenRatio float64
	profile       generationProfile
}

func NewModeWithProfile(size, maxCage int, givenRatio float64, profile generationProfile) Mode {
	return Mode{
		Size:          size,
		MaxCage:       maxCage,
		GivenRatio:    givenRatio,
		MinGivenRatio: givenRatio,
		profile:       profile,
	}
}

var eloBands = []Mode{
	{
		Size:          5,
		MaxCage:       3,
		GivenRatio:    0.70,
		MinGivenRatio: 0.30,
		profile: generationProfile{
			cageWeights:       []int{0, 5, 6, 3},
			frontierSamples:   3,
			shapeBias:         shapeBiasCompact,
			minGivensByCage:   []int{0, 1, 0, 0},
			maxSingletonCages: -1,
		},
	},
	{
		Size:          6,
		MaxCage:       3,
		GivenRatio:    0.55,
		MinGivenRatio: 0.25,
		profile: generationProfile{
			cageWeights:       []int{0, 3, 5, 4},
			frontierSamples:   3,
			shapeBias:         shapeBiasCompact,
			maxSingletonCages: -1,
		},
	},
	{
		Size:          7,
		MaxCage:       4,
		GivenRatio:    0.35,
		MinGivenRatio: 0.15,
		profile: generationProfile{
			cageWeights:       []int{0, 0, 3, 5, 4},
			frontierSamples:   2,
			shapeBias:         shapeBiasNeutral,
			maxSingletonCages: 1,
		},
	},
	{
		Size:          8,
		MaxCage:       4,
		GivenRatio:    0.30,
		MinGivenRatio: 0.10,
		profile: generationProfile{
			cageWeights:       []int{0, 0, 1, 4, 5},
			frontierSamples:   3,
			shapeBias:         shapeBiasWinding,
			maxSingletonCages: 1,
		},
	},
	{
		Size:          9,
		MaxCage:       5,
		GivenRatio:    0.25,
		MinGivenRatio: 0,
		profile: generationProfile{
			cageWeights:       []int{0, 0, 1, 2, 4, 5},
			frontierSamples:   4,
			shapeBias:         shapeBiasWinding,
			maxSingletonCages: 1,
		},
	},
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
	return generatePuzzleSeededWithProfile(m.Size, m.Size, m.MaxCage, m.GivenRatio, m.profile, rng)
}

func (m Mode) generateLayout(rng *rand.Rand) (layout, error) {
	return generateLayout(m.Size, m.Size, m.MaxCage, m.profile.withDefaults(m.MaxCage), rng)
}
