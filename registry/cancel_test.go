package registry

import (
	"context"
	"errors"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

func TestEloGeneratorsStopOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	for _, entry := range Entries() {
		for _, variant := range entry.Variants {
			spawner, ok := variant.Elo.(game.CancellableEloSpawner)
			if !ok {
				t.Fatalf("%s: Elo generator does not take a context", entry.Definition.Name)
			}
			for _, elo := range []int{0, 1500, 3000} {
				_, _, err := spawner.SpawnEloContext(ctx, "canceled", difficulty.Elo(elo))
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("%s at Elo %d: err = %v, want context.Canceled", entry.Definition.Name, elo, err)
				}
			}
		}
	}
}
