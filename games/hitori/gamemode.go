package hitori

import (
	_ "embed"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/gameentry"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

//go:embed help.md
var HelpContent string

type HitoriMode struct {
	Size       int
	BlackRatio float64
}

func NewMode(size int, blackRatio float64) HitoriMode {
	return HitoriMode{
		Size:       size,
		BlackRatio: blackRatio,
	}
}

// eloBands holds generator parameters for equal-width Elo bands, easiest
// first. spawnElo picks the band for the target Elo, then tunes it.
var eloBands = []HitoriMode{
	NewMode(5, 0.32),
	NewMode(6, 0.32),
	NewMode(8, 0.30),
	NewMode(9, 0.30),
	NewMode(10, 0.30),
	NewMode(12, 0.28),
}

var Definition = puzzle.NewDefinition(puzzle.DefinitionSpec{
	Name:        "Hitori",
	Description: "Shade the cells to eliminate duplicates.",
})

var Entry = gameentry.NewEntry(gameentry.EntrySpec{
	Definition: Definition,
	Help:       HelpContent,
	Import:     game.AdaptImport(ImportModel),
	DefaultElo: 1800,
	Elo:        game.EloFunc(spawnElo),
	Print:      PDFPrintAdapter,
})
