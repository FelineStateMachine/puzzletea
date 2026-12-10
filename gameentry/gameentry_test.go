package gameentry

import (
	"context"
	"errors"
	"math/rand/v2"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

type eloRecorder struct {
	calledWithCanceledContext bool
	gotElo                    difficulty.Elo
}

func (r *eloRecorder) spawn(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	r.gotElo = elo
	if err := ctx.Err(); err != nil {
		r.calledWithCanceledContext = true
		return nil, difficulty.Report{}, err
	}
	return nil, difficulty.Report{}, nil
}

func newTestEntry(r *eloRecorder) Entry {
	return NewEntry(EntrySpec{
		Definition: puzzle.NewDefinition(puzzle.DefinitionSpec{Name: "Sudoku", Description: "Rules"}),
		Help:       "Rules",
		Import:     func([]byte) (game.Gamer, error) { return nil, nil },
		DefaultElo: 1200,
		Elo:        game.EloFunc(r.spawn),
	})
}

func TestNewEntryBuildsDefaultVariant(t *testing.T) {
	entry := newTestEntry(&eloRecorder{})

	if got, want := len(entry.Variants), 1; got != want {
		t.Fatalf("len(Variants) = %d, want %d", got, want)
	}
	variant := entry.Variants[0]
	if got, want := variant.Definition.ID, puzzle.VariantID("sudoku"); got != want {
		t.Fatalf("variant ID = %q, want %q", got, want)
	}
	if got, want := variant.Definition.DefaultElo, difficulty.Elo(1200); got != want {
		t.Fatalf("DefaultElo = %d, want %d", got, want)
	}
	if got, want := entry.Definition.Variants[0].Title, "Sudoku"; got != want {
		t.Fatalf("definition variant title = %q, want %q", got, want)
	}
	if variant.Seeded == nil || variant.Elo == nil {
		t.Fatal("variant spawners are nil")
	}
}

func TestVariantEloSpawnerPreservesCancellation(t *testing.T) {
	r := &eloRecorder{}
	entry := newTestEntry(r)
	spawner, ok := entry.Variants[0].Elo.(game.CancellableEloSpawner)
	if !ok {
		t.Fatal("variant Elo spawner does not implement game.CancellableEloSpawner")
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, _, err := spawner.SpawnEloContext(ctx, "seed", 1200)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("SpawnEloContext error = %v, want context.Canceled", err)
	}
	if !r.calledWithCanceledContext {
		t.Fatal("generator did not receive the canceled context")
	}
}

func TestVariantSeededSpawnerUsesDefaultEloAndCancellation(t *testing.T) {
	r := &eloRecorder{}
	entry := newTestEntry(r)
	spawner, ok := entry.Variants[0].Seeded.(game.CancellableSeededSpawner)
	if !ok {
		t.Fatal("variant seeded spawner does not implement game.CancellableSeededSpawner")
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := spawner.SpawnSeededContext(ctx, rand.New(rand.NewPCG(1, 2)))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("SpawnSeededContext error = %v, want context.Canceled", err)
	}
	if !r.calledWithCanceledContext {
		t.Fatal("generator did not receive the canceled context")
	}
	if got, want := r.gotElo, difficulty.Elo(1200); got != want {
		t.Fatalf("seeded Elo = %d, want %d", got, want)
	}
}
