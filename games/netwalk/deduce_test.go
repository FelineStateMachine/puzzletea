package netwalk

import (
	"context"
	"testing"
)

func TestDeducePuzzleCountsOpenChoicesAndForcedRounds(t *testing.T) {
	// A 2x2 loop-free path: both elbows fit only one way in their corners,
	// and each leaf has two openings until its elbow neighbor settles it.
	p := newPuzzle(2)
	p.Tiles[0][0] = tile{BaseMask: east, Kind: serverCell}
	p.Tiles[0][1] = tile{BaseMask: west | south, Kind: nodeCell}
	p.Tiles[1][1] = tile{BaseMask: north | west, Kind: nodeCell}
	p.Tiles[1][0] = tile{BaseMask: east, Kind: nodeCell}

	got := deducePuzzle(p)
	if want := 6; got.initialChoices != want {
		t.Fatalf("initialChoices = %d, want %d", got.initialChoices, want)
	}
	if got.passes != 1 {
		t.Fatalf("passes = %d, want 1", got.passes)
	}
	if got.unresolved != 0 {
		t.Fatalf("unresolved = %d, want 0", got.unresolved)
	}
}

func TestDeducePuzzleRatesFixedPictureAtZero(t *testing.T) {
	// A straight line in an otherwise empty row: the board edge and the
	// empty cells leave every tile a single orientation.
	p := newPuzzle(4)
	p.Tiles[1][0] = tile{BaseMask: east, Kind: serverCell}
	p.Tiles[1][1] = tile{BaseMask: east | west, Rotation: 1, Kind: nodeCell}
	p.Tiles[1][2] = tile{BaseMask: east | west, Kind: nodeCell}
	p.Tiles[1][3] = tile{BaseMask: west, Rotation: 2, Kind: nodeCell}

	report := netwalkDifficultyReport(0, NewMode(4, 0.25, miniProfile), p)
	if report.Metrics["free_orientations"] != 0 {
		t.Fatalf("free_orientations = %v, want 0", report.Metrics["free_orientations"])
	}
	if report.ActualElo != 0 {
		t.Fatalf("ActualElo = %d, want 0", report.ActualElo)
	}
}

func TestSpawnEloReachesEasiestTarget(t *testing.T) {
	for _, seed := range []string{"a", "b", "c", "d"} {
		_, report, err := spawnElo(context.Background(), seed, 0)
		if err != nil {
			t.Fatalf("spawnElo(%q, 0) error = %v", seed, err)
		}
		if report.ActualElo > 100 {
			t.Fatalf("spawnElo(%q, 0) ActualElo = %d, want <= 100", seed, report.ActualElo)
		}
	}
}
