// Package game defines the plugin interface for puzzle games.
package game

import (
	"context"
	"math/rand/v2"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

// Gamer is the interface that an active game instance must implement.
type Gamer interface {
	GetDebugInfo() string
	GetFullHelp() [][]key.Binding

	GetSave() ([]byte, error)
	IsSolved() bool
	Reset() Gamer
	SetTitle(string) Gamer

	Init() tea.Cmd
	View() string
	Update(msg tea.Msg) (Gamer, tea.Cmd)
}

// Spawner creates a new game instance.
type Spawner interface {
	Spawn() (Gamer, error)
}

// SeededSpawner creates a new game instance using a deterministic RNG.
// This enables reproducible puzzle generation for daily puzzles.
type SeededSpawner interface {
	Spawner
	SpawnSeeded(rng *rand.Rand) (Gamer, error)
}

// CancellableSeededSpawner optionally supports context-aware deterministic
// generation so callers can cancel long-running seeded spawn work.
type CancellableSeededSpawner interface {
	SeededSpawner
	SpawnSeededContext(ctx context.Context, rng *rand.Rand) (Gamer, error)
}

// ReportingSeededSpawner optionally returns the difficulty report of a
// deterministic spawn, so daily, weekly and seeded games keep their Elo.
type ReportingSeededSpawner interface {
	SpawnSeededReport(ctx context.Context, rng *rand.Rand) (Gamer, difficulty.Report, error)
}

// SpawnSeededWithReport spawns from a seeded spawner with ctx, returning the
// difficulty report when the spawner provides one.
func SpawnSeededWithReport(ctx context.Context, spawner SeededSpawner, rng *rand.Rand) (Gamer, difficulty.Report, error) {
	switch s := spawner.(type) {
	case ReportingSeededSpawner:
		return s.SpawnSeededReport(ctx, rng)
	case CancellableSeededSpawner:
		g, err := s.SpawnSeededContext(ctx, rng)
		return g, difficulty.Report{}, err
	default:
		g, err := spawner.SpawnSeeded(rng)
		return g, difficulty.Report{}, err
	}
}

// EloSpawner creates a deterministic game instance from seed text and Elo.
type EloSpawner interface {
	SpawnElo(seed string, elo difficulty.Elo) (Gamer, difficulty.Report, error)
}

// CancellableEloSpawner optionally supports context-aware Elo generation.
type CancellableEloSpawner interface {
	EloSpawner
	SpawnEloContext(ctx context.Context, seed string, elo difficulty.Elo) (Gamer, difficulty.Report, error)
}

// EloFunc adapts a context-aware generator function to CancellableEloSpawner.
type EloFunc func(ctx context.Context, seed string, elo difficulty.Elo) (Gamer, difficulty.Report, error)

func (f EloFunc) SpawnElo(seed string, elo difficulty.Elo) (Gamer, difficulty.Report, error) {
	return f(context.Background(), seed, elo)
}

func (f EloFunc) SpawnEloContext(ctx context.Context, seed string, elo difficulty.Elo) (Gamer, difficulty.Report, error) {
	return f(ctx, seed, elo)
}

func AdaptImport[T Gamer](fn func([]byte) (T, error)) func([]byte) (Gamer, error) {
	return func(data []byte) (Gamer, error) {
		return fn(data)
	}
}

// NormalizeName lowercases and replaces hyphens/underscores with spaces for
// fuzzy matching of CLI arguments to game names and aliases.
func NormalizeName(s string) string {
	return puzzle.NormalizeName(s)
}

// SpawnCompleteMsg is sent when an async Spawn() call finishes.
type SpawnCompleteMsg struct {
	Game   Gamer
	Report difficulty.Report
	Err    error
}

// HelpToggleMsg is sent from the root model to games when the user toggles
// the full help display with Ctrl+H.
type HelpToggleMsg struct{ Show bool }
