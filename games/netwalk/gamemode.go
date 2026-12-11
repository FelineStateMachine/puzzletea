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

// eloBand holds generator parameters for one equal-width Elo band. The board
// size and growth profile are fixed for the band; the fill ratio rises from
// MinFill at the band's lowest Elo to MaxFill at its highest.
type eloBand struct {
	Size    int
	MinFill float64
	MaxFill float64
	Profile generateProfile
}

// eloBands lists the bands easiest first. The fill ranges are set so each
// band's puzzles rate across its own Elo range and meet the next band's.
var eloBands = []eloBand{
	{Size: 5, MinFill: 0.12, MaxFill: 0.54, Profile: miniProfile},
	{Size: 7, MinFill: 0.35, MaxFill: 0.67, Profile: easyProfile},
	{Size: 9, MinFill: 0.45, MaxFill: 0.73, Profile: mediumProfile},
	{Size: 11, MinFill: 0.47, MaxFill: 0.74, Profile: hardProfile},
	{Size: 13, MinFill: 0.61, MaxFill: 0.90, Profile: expertProfile},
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
