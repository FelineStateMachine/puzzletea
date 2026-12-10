// Package gameentry builds runtime game entries from puzzle definitions and
// each game's Elo generator.
package gameentry

import (
	"context"
	"fmt"
	"math/rand/v2"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/export/pdf"
	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

type VariantEntry struct {
	Definition puzzle.VariantDef
	Elo        game.EloSpawner
	Seeded     game.SeededSpawner
}

type Entry struct {
	Definition puzzle.Definition
	Help       string
	Import     func([]byte) (game.Gamer, error)
	Variants   []VariantEntry
	Print      pdfexport.PrintAdapter
}

type EntrySpec struct {
	Definition puzzle.Definition
	Help       string
	Import     func([]byte) (game.Gamer, error)
	// DefaultElo is the starting difficulty for the game's single variant.
	DefaultElo difficulty.Elo
	// Elo generates a puzzle for a seed and target Elo.
	Elo   game.EloSpawner
	Print pdfexport.PrintAdapter
}

// NewEntry builds the runtime entry for a game. A definition without variants
// gets one variant named after the game.
func NewEntry(spec EntrySpec) Entry {
	definition := spec.Definition
	if spec.Elo == nil {
		panic(fmt.Sprintf("gameentry: definition %q has no Elo generator", definition.Name))
	}
	if len(definition.Variants) == 0 {
		definition.Variants = []puzzle.VariantDef{{
			ID:          puzzle.CanonicalVariantID(definition.Name),
			Title:       definition.Name,
			Description: definition.Description,
			DefaultElo:  spec.DefaultElo,
		}}
	}

	variants := make([]VariantEntry, 0, len(definition.Variants))
	for _, variant := range definition.Variants {
		if err := difficulty.ValidateElo(variant.DefaultElo); err != nil {
			panic(fmt.Sprintf("gameentry: definition %q variant %q default Elo is invalid: %v", definition.Name, variant.Title, err))
		}
		variants = append(variants, VariantEntry{
			Definition: variant,
			Elo:        spec.Elo,
			Seeded:     seededSpawner{elo: spec.Elo, defaultElo: variant.DefaultElo},
		})
	}

	return Entry{
		Definition: definition,
		Help:       spec.Help,
		Import:     spec.Import,
		Variants:   variants,
		Print:      spec.Print,
	}
}

// seededSpawner draws an Elo seed from an RNG so daily, weekly and seeded
// runs produce a puzzle at the variant's default Elo.
type seededSpawner struct {
	elo        game.EloSpawner
	defaultElo difficulty.Elo
}

func (s seededSpawner) Spawn() (game.Gamer, error) {
	return s.SpawnSeeded(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
}

func (s seededSpawner) SpawnSeeded(rng *rand.Rand) (game.Gamer, error) {
	return s.SpawnSeededContext(context.Background(), rng)
}

func (s seededSpawner) SpawnSeededContext(ctx context.Context, rng *rand.Rand) (game.Gamer, error) {
	if rng == nil {
		return nil, fmt.Errorf("nil RNG")
	}
	seed := fmt.Sprintf("variant-seeded:%016x:%016x", rng.Uint64(), rng.Uint64())
	var (
		g   game.Gamer
		err error
	)
	if cancellable, ok := s.elo.(game.CancellableEloSpawner); ok {
		g, _, err = cancellable.SpawnEloContext(ctx, seed, s.defaultElo)
	} else {
		g, _, err = s.elo.SpawnElo(seed, s.defaultElo)
	}
	return g, err
}
