package schedule

import (
	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/internal/seedhash"
	"github.com/FelineStateMachine/puzzletea/registry"
)

type Entry struct {
	Spawner  game.SeededSpawner
	GameType string
	Mode     string
}

func BuildEligibleModes(entries []registry.DailyEntry) []Entry {
	result := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		result = append(result, Entry{
			Spawner:  entry.Spawner,
			GameType: entry.GameType,
			Mode:     entry.Mode,
		})
	}
	return result
}

func SelectBySeed(seed string, entries []Entry) (Entry, bool) {
	return seedhash.Pick(seed, entries, func(e Entry) []string {
		return []string{e.GameType, e.Mode}
	})
}
