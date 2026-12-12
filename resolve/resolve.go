package resolve

import (
	"errors"
	"fmt"
	"strings"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/internal/seedhash"
	"github.com/FelineStateMachine/puzzletea/puzzle"
	"github.com/FelineStateMachine/puzzletea/registry"
)

// VariantEntry finds a variant of entry by title or ID. An empty name selects
// the default variant.
func VariantEntry(entry registry.Entry, name string) (registry.VariantEntry, error) {
	if len(entry.Variants) == 0 {
		return registry.VariantEntry{}, fmt.Errorf("game %q has no available variants", entry.Definition.Name)
	}
	if name == "" {
		return entry.Variants[0], nil
	}

	norm := puzzle.NormalizeName(name)
	for _, variant := range entry.Variants {
		if puzzle.NormalizeName(variant.Definition.Title) == norm || puzzle.NormalizeName(string(variant.Definition.ID)) == norm {
			return variant, nil
		}
	}

	return registry.VariantEntry{}, fmt.Errorf("unknown variant %q for %s; set difficulty with --difficulty 0..3000\n\nAvailable variants:\n  %s",
		name, entry.Definition.Name, strings.Join(VariantNames(entry), "\n  "))
}

func VariantNames(entry registry.Entry) []string {
	names := make([]string, 0, len(entry.Variants))
	for _, variant := range entry.Variants {
		names = append(names, variant.Definition.Title)
	}
	return names
}

type seededEntry struct {
	spawner  game.SeededSpawner
	gameType string
	mode     string
}

func seededModeForDefinition(seed string, entry registry.Entry) (seededEntry, bool) {
	var seeded []seededEntry
	for _, variant := range entry.Variants {
		if variant.Seeded != nil {
			seeded = append(seeded, seededEntry{
				spawner:  variant.Seeded,
				gameType: entry.Definition.Name,
				mode:     variant.Definition.Title,
			})
		}
	}
	return seedhash.Pick(seed, seeded, seededEntry.key)
}

func (e seededEntry) key() []string {
	return []string{e.gameType, e.mode}
}

// SeededMode selects a game type and mode from all available modes across
// all categories using rendezvous hashing (highest random weight). Each
// eligible mode is scored by hashing the seed string together with its
// (gameType, modeTitle) pair; the highest score wins.
//
// This is resilient to changes in the category/mode lists: adding or
// removing a mode only affects seeds where the changed entry would have
// been the winner.
func SeededMode(seed string, entries []registry.Entry) (game.SeededSpawner, string, string, error) {
	var candidates []seededEntry
	for _, entry := range entries {
		if selected, ok := seededModeForDefinition(seed, entry); ok {
			candidates = append(candidates, selected)
		}
	}
	best, found := seedhash.Pick(seed, candidates, seededEntry.key)
	if !found {
		return nil, "", "", errors.New("no seeded modes available")
	}
	return best.spawner, best.gameType, best.mode, nil
}
