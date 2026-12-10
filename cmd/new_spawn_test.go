package cmd

import (
	"testing"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/puzzle"
	"github.com/FelineStateMachine/puzzletea/registry"
)

type testSpawnGamer struct{}

func (testSpawnGamer) GetDebugInfo() string                 { return "" }
func (testSpawnGamer) GetFullHelp() [][]key.Binding         { return nil }
func (testSpawnGamer) GetSave() ([]byte, error)             { return []byte(`{}`), nil }
func (testSpawnGamer) IsSolved() bool                       { return false }
func (testSpawnGamer) Reset() game.Gamer                    { return testSpawnGamer{} }
func (testSpawnGamer) SetTitle(string) game.Gamer           { return testSpawnGamer{} }
func (testSpawnGamer) Init() tea.Cmd                        { return nil }
func (testSpawnGamer) View() string                         { return "" }
func (testSpawnGamer) Update(tea.Msg) (game.Gamer, tea.Cmd) { return testSpawnGamer{}, nil }

type testEloSpawner struct {
	called bool
	seed   string
	elo    difficulty.Elo
}

func (s *testEloSpawner) SpawnElo(seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	s.called = true
	s.seed = seed
	s.elo = elo
	return testSpawnGamer{}, difficulty.Report{
		TargetElo:  elo,
		ActualElo:  elo,
		Confidence: difficulty.ConfidenceHigh,
	}, nil
}

func TestSpawnFromVariantUsesDefaultEloWhenDifficultyOmitted(t *testing.T) {
	defaultElo := difficulty.Elo(1200)
	spawner := &testEloSpawner{}
	variant := registry.VariantEntry{
		Definition: puzzle.VariantDef{Title: "Rule", DefaultElo: defaultElo},
		Elo:        spawner,
	}

	_, report, err := spawnFromVariant(variant, "", nil, "generated-name")
	if err != nil {
		t.Fatalf("spawnFromVariant returned error: %v", err)
	}
	if !spawner.called {
		t.Fatal("expected SpawnElo to be called")
	}
	if spawner.seed != "generated-name" {
		t.Fatalf("Elo seed = %q, want generated save name", spawner.seed)
	}
	if spawner.elo != defaultElo || report.TargetElo != defaultElo || report.Confidence == "" {
		t.Fatalf("Elo/report = (%d, %#v), want default report", spawner.elo, report)
	}
}

func TestSpawnFromVariantExplicitDifficultyOverridesDefault(t *testing.T) {
	explicit := difficulty.Elo(2200)
	spawner := &testEloSpawner{}
	variant := registry.VariantEntry{
		Definition: puzzle.VariantDef{Title: "Rule", DefaultElo: 800},
		Elo:        spawner,
	}

	_, _, err := spawnFromVariant(variant, "user-seed", &explicit, "generated-name")
	if err != nil {
		t.Fatalf("spawnFromVariant returned error: %v", err)
	}
	if spawner.elo != explicit {
		t.Fatalf("Elo = %d, want explicit %d", spawner.elo, explicit)
	}
	if spawner.seed != "user-seed" {
		t.Fatalf("seed = %q, want explicit seed", spawner.seed)
	}
}
