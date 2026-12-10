package packexport

import (
	"testing"

	"github.com/FelineStateMachine/puzzletea/export/pdf"
)

func TestAnnotatePuzzlesForPrintMapsRetiredPresetsToElo(t *testing.T) {
	puzzles := []pdfexport.Puzzle{
		{Category: "Sudoku", ModeSelection: "Diabolical"},
		{Category: "Sudoku", ModeSelection: "Sudoku"},
	}

	AnnotatePuzzlesForPrint(puzzles)

	if got, want := puzzles[0].DifficultyScore, 1.0; got != want {
		t.Fatalf("preset DifficultyScore = %v, want %v", got, want)
	}
	if got, want := puzzles[0].DifficultyConfidence, pdfexport.DifficultyConfidenceHigh; got != want {
		t.Fatalf("preset DifficultyConfidence = %q, want %q", got, want)
	}
	if got, want := puzzles[0].DifficultySource, "legacy preset Elo"; got != want {
		t.Fatalf("preset DifficultySource = %q, want %q", got, want)
	}
	if got, want := puzzles[1].DifficultyScore, 0.5; got != want {
		t.Fatalf("fallback DifficultyScore = %v, want %v", got, want)
	}
	if got, want := puzzles[1].DifficultySource, "no Elo fallback"; got != want {
		t.Fatalf("fallback DifficultySource = %q, want %q", got, want)
	}
}
