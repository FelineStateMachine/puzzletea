package netwalk

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type NetwalkMode struct {
	Size      int
	FillRatio float64
	Profile   generateProfile
}

func NewMode(size int, fillRatio float64, profile generateProfile) NetwalkMode {
	return NetwalkMode{
		Size:      size,
		FillRatio: fillRatio,
		Profile:   profile,
	}
}

var (
	miniProfile = generateProfile{
		ParentDegreeWeights:    [5]int{16, 16, 6, -8, -12},
		OrthogonalPackedWeight: 2,
		DiagonalPackedWeight:   1,
		SpanGrowthWeight:       12,
		MinSpanRatio:           0.55,
	}
	easyProfile = generateProfile{
		ParentDegreeWeights:    [5]int{14, 14, 8, -4, -8},
		OrthogonalPackedWeight: 4,
		DiagonalPackedWeight:   2,
		SpanGrowthWeight:       14,
		MinSpanRatio:           0.62,
	}
	mediumProfile = generateProfile{
		ParentDegreeWeights:    [5]int{10, 10, 12, 2, -4},
		OrthogonalPackedWeight: 6,
		DiagonalPackedWeight:   3,
		SpanGrowthWeight:       14,
		MinSpanRatio:           0.70,
	}
	hardProfile = generateProfile{
		ParentDegreeWeights:    [5]int{6, 6, 16, 8, 0},
		OrthogonalPackedWeight: 8,
		DiagonalPackedWeight:   4,
		SpanGrowthWeight:       16,
		MinSpanRatio:           0.78,
	}
	expertProfile = generateProfile{
		ParentDegreeWeights:    [5]int{4, 4, 18, 10, 2},
		OrthogonalPackedWeight: 10,
		DiagonalPackedWeight:   5,
		SpanGrowthWeight:       18,
		MinSpanRatio:           0.84,
	}
)

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then tunes it.
var eloBands = []NetwalkMode{
	NewMode(5, 0.50, miniProfile),
	NewMode(7, 0.57, easyProfile),
	NewMode(9, 0.64, mediumProfile),
	NewMode(11, 0.72, hardProfile),
	NewMode(13, 0.78, expertProfile),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Netwalk",
	Description: "Rotate network tiles until every computer connects to the server.",
	Aliases:     []string{"network"},
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1500,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
