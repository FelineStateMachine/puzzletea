package daily

import (
	"math/rand/v2"
	"time"

	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/internal/seedhash"
	"github.com/FelineStateMachine/puzzletea/namegen"
	"github.com/FelineStateMachine/puzzletea/registry"
	"github.com/FelineStateMachine/puzzletea/schedule"
)

type Entry = schedule.Entry

var eligibleModes = buildEligibleModes()

func buildEligibleModes() []Entry {
	return schedule.BuildEligibleModes(registry.DailyEntries())
}

// Seed returns a deterministic uint64 seed derived from the date.
func Seed(date time.Time) uint64 {
	return seedhash.Sum(date.Format("2006-01-02"))
}

// RNG creates a deterministic RNG seeded from the given date.
func RNG(date time.Time) *rand.Rand {
	return seedhash.New(Seed(date))
}

// Name generates the daily puzzle name in the format:
// "Daily Feb 14 26 - amber-falcon"
//
// Name uses its own sub-RNG derived from the date so that changes to
// the namegen word lists cannot affect mode selection or puzzle generation.
func Name(date time.Time) string {
	nameRNG := seedhash.Rand("name:" + date.Format("2006-01-02"))
	return "Daily " + date.Format("Jan _2 06") + " - " + namegen.GenerateSeeded(nameRNG)
}

// Mode selects the daily mode from the eligible pool using rendezvous
// hashing (highest random weight). Each entry is scored by hashing the
// date together with its (GameType, Mode) pair; the highest score wins.
//
// This is resilient to changes in the pool: adding or removing an entry
// only affects dates where the changed entry would have been the winner.
func Mode(date time.Time) (game.SeededSpawner, string, string) {
	if len(eligibleModes) == 0 {
		return nil, "", ""
	}

	dateStr := date.Format("2006-01-02")
	best, found := schedule.SelectBySeed(dateStr, eligibleModes)
	if !found {
		return nil, "", ""
	}
	return best.Spawner, best.GameType, best.Mode
}
