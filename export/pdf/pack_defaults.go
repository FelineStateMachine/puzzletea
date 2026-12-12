package pdfexport

import "github.com/FelineStateMachine/puzzletea/difficulty"

// DefaultAdvert is the title-page line printed when a pack sets none.
const DefaultAdvert = "Find more puzzles at github.com/FelineStateMachine/puzzletea"

// FlattenPuzzles joins the puzzles of every document, in order.
func FlattenPuzzles(docs []PackDocument) []Puzzle {
	puzzles := []Puzzle{}
	for _, doc := range docs {
		puzzles = append(puzzles, doc.Puzzles...)
	}
	return puzzles
}

// EloPtr records an Elo in a JSONL record, or nil when the generator gave
// no difficulty report.
func EloPtr(elo difficulty.Elo, confidence difficulty.Confidence) *int {
	if confidence == "" {
		return nil
	}
	v := int(elo)
	return &v
}
