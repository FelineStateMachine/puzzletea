package hashiwokakero

import (
	"context"
	"math"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

func (h HashiMode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return generateHashiElo(ctx, seed, elo, []HashiMode{h})
}

type hashiCandidate struct {
	mode   HashiMode
	puzzle Puzzle
}

func generateHashiElo(ctx context.Context, seed string, elo difficulty.Elo, modes []HashiMode) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	var candidateModes []HashiMode
	for _, mode := range modes {
		for range hashiCandidateCount(elo, mode) {
			candidateModes = append(candidateModes, mode)
		}
	}
	best, report, err := difficulty.SelectBestCandidate(ctx, difficulty.CandidateSearch[hashiCandidate]{
		Target: elo,
		Count:  len(candidateModes),
		Build: func(candidate int) (hashiCandidate, difficulty.Report, error) {
			mode := candidateModes[candidate]
			puzzle, err := GeneratePuzzleSeeded(mode, difficulty.EloRNG("hashiwokakero", difficulty.CandidateSeed(seed, candidate), elo))
			if err != nil {
				return hashiCandidate{}, difficulty.Report{}, err
			}
			return hashiCandidate{mode, puzzle}, hashiDifficultyReport(elo, puzzle), nil
		},
		Done: func(best difficulty.Report, _ int) bool {
			return difficulty.Within(best, elo, hashiEloTolerance)
		},
	})
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return New(best.mode, best.puzzle), report, nil
}

func hashiDifficultyReport(target difficulty.Elo, puzzle Puzzle) difficulty.Report {
	grade := gradeHashiLogic(puzzle)
	solutions := 1
	if !grade.Solved {
		solutions = countHashiSolutions(puzzle, 2)
	}
	metrics := hashiDifficultyMetrics(puzzle, solutions)
	addLogicMetrics(metrics, grade)
	confidence := difficulty.ConfidenceHigh
	if solutions != 1 {
		confidence = difficulty.ConfidenceLow
	}
	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  hashiActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

func hashiDifficultyMetrics(puzzle Puzzle, solutions int) difficulty.Metrics {
	cells := puzzle.Width * puzzle.Height
	islands := len(puzzle.Islands)
	totalRequired := 0
	maxRequired := 0
	for _, island := range puzzle.Islands {
		totalRequired += island.Required
		maxRequired = max(maxRequired, island.Required)
	}
	return difficulty.Metrics{
		"width":             float64(puzzle.Width),
		"height":            float64(puzzle.Height),
		"cells":             float64(cells),
		"islands":           float64(islands),
		"island_density":    difficulty.Ratio(islands, cells),
		"total_required":    float64(totalRequired),
		"avg_required":      difficulty.Ratio(totalRequired, islands),
		"max_required":      float64(maxRequired),
		"connectable_pairs": float64(len(connectableIslandPairs(&puzzle))),
		"solution_count":    float64(solutions),
	}
}

var techniqueEffort = [techCount]float64{
	techComplete:      0.25,
	techFull:          0.5,
	techLimit:         1,
	techIsolation:     4,
	techContradiction: 10,
}

func addLogicMetrics(metrics difficulty.Metrics, grade logicGrade) {
	difficulty.AddLogicMetrics(metrics, grade.Solved, int(grade.Hardest), techniqueNames[:], grade.Uses[:], techniqueEffort[:])
}

func hashiActualElo(metrics difficulty.Metrics) difficulty.Elo {
	effort := 1.0
	if metrics["logic_solved"] == 1 {
		effort = difficulty.Normalize(math.Log(metrics["logic_effort"]), math.Log(hashiMinEffort), math.Log(hashiMaxEffort))
	}
	size := difficulty.Normalize(math.Sqrt(metrics["cells"]), 7, 13)
	score := hashiSizeWeight*size + (1-hashiSizeWeight)*effort
	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

const (
	hashiSizeWeight   = 0.2
	hashiMinEffort    = 2.0
	hashiMaxEffort    = 150.0
	hashiEloTolerance = 20
)

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return generateHashiElo(ctx, seed, elo, hashiModesForElo(elo))
}

func hashiModesForElo(elo difficulty.Elo) []HashiMode {
	var modes []HashiMode
	for _, band := range difficulty.NearestBands(elo, len(eloBands)) {
		modes = append(modes, eloBands[band])
	}
	return modes
}

// hashiCandidateCount gives every board three times the shared candidate
// budget. Effort scores move in coarse steps, so a few draws often miss the
// target, and with runaway solver searches capped each draw stays cheap. The
// search still stops at the first candidate within hashiEloTolerance.
func hashiCandidateCount(elo difficulty.Elo, mode HashiMode) int {
	return 3 * difficulty.CandidateCount(elo)
}
