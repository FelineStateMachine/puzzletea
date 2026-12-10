// Package legacypreset knows the named difficulty presets (Easy, Hard,
// Expert, ...) that games offered before difficulty became a plain Elo target.
// Old saves, stats and JSONL exports may still carry those names; this package
// maps them to the Elo each preset generated. Nothing new should use it.
package legacypreset

import (
	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

// Elo returns the Elo a named preset generated for a game. Both names are
// matched after normalization.
func Elo(gameName, presetName string) (difficulty.Elo, bool) {
	elo, ok := presetElo[puzzle.NormalizeName(gameName)][puzzle.NormalizeName(presetName)]
	return difficulty.Elo(elo), ok
}

// Keys are normalized game names, then normalized preset names.
var presetElo = map[string]map[string]int{
	"fillomino": {
		"mini 5x5":     300,
		"easy 6x6":     700,
		"medium 8x8":   1300,
		"hard 10x10":   2000,
		"expert 12x12": 2600,
	},
	"hashiwokakero": {
		"easy 7x7":     250,
		"medium 7x7":   500,
		"hard 7x7":     800,
		"easy 9x9":     700,
		"medium 9x9":   1100,
		"hard 9x9":     1500,
		"easy 11x11":   1300,
		"medium 11x11": 1700,
		"hard 11x11":   2100,
		"easy 13x13":   1900,
		"medium 13x13": 2400,
		"hard 13x13":   2900,
	},
	"hitori": {
		"mini":   300,
		"easy":   700,
		"medium": 1300,
		"tricky": 1800,
		"hard":   2300,
		"expert": 2800,
	},
	"lights out": {
		"easy":    0,
		"medium":  1000,
		"hard":    2000,
		"extreme": 3000,
	},
	"netwalk": {
		"mini 5x5":     400,
		"easy 7x7":     900,
		"medium 9x9":   1500,
		"hard 11x11":   2200,
		"expert 13x13": 2800,
	},
	"nonogram": {
		"mini":     100,
		"pocket":   450,
		"teaser":   800,
		"standard": 1000,
		"classic":  1300,
		"tricky":   1600,
		"large":    1900,
		"grand":    2200,
		"epic":     2600,
		"massive":  2900,
	},
	"nurikabe": {
		"mini":   300,
		"easy":   800,
		"medium": 1400,
		"hard":   2100,
		"expert": 2700,
	},
	"ripple effect": {
		"mini 5x5":   400,
		"easy 6x6":   900,
		"medium 7x7": 1500,
		"hard 8x8":   2200,
		"expert 9x9": 2800,
	},
	"shikaku": {
		"mini 5x5":     300,
		"easy 7x7":     800,
		"medium 8x8":   1400,
		"hard 10x10":   2100,
		"expert 12x12": 2700,
	},
	"spell puzzle": {
		"beginner": 0,
		"easy":     600,
		"medium":   1500,
		"hard":     2400,
	},
	"sudoku": {
		"beginner":   0,
		"easy":       600,
		"medium":     1200,
		"hard":       1800,
		"expert":     2400,
		"diabolical": 3000,
	},
	"sudoku rgb": {
		"beginner":   0,
		"easy":       600,
		"medium":     1200,
		"hard":       1800,
		"expert":     2400,
		"diabolical": 3000,
	},
	"takuzu": {
		"beginner":  300,
		"easy":      700,
		"medium":    1100,
		"tricky":    1600,
		"hard":      2100,
		"very hard": 2500,
		"extreme":   2900,
	},
	"takuzu+": {
		"beginner":  300,
		"easy":      700,
		"medium":    1100,
		"tricky":    1600,
		"hard":      2100,
		"very hard": 2500,
		"extreme":   2900,
	},
	"word search": {
		"easy 10x10":   600,
		"medium 15x15": 1500,
		"hard 20x20":   2400,
	},
}
