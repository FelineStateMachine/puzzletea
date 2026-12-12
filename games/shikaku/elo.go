package shikaku

import (
	"context"
	"math"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

func (s ShikakuMode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return generateShikakuElo(ctx, seed, elo, []ShikakuMode{s})
}

type shikakuCandidate struct {
	mode   ShikakuMode
	puzzle Puzzle
}

func generateShikakuElo(ctx context.Context, seed string, elo difficulty.Elo, modes []ShikakuMode) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	// One round tries each mode's rectangle-size spread; later rounds repeat
	// it with fresh seeds until the best lands within the retry tolerance.
	var round []ShikakuMode
	for _, base := range modes {
		count := shikakuCandidateCount(base, elo)
		for i := range count {
			mode := base
			mode.MaxRectSize = shikakuCandidateRectSize(base.MaxRectSize, i, count)
			round = append(round, mode)
		}
	}
	best, report, err := difficulty.SelectBestCandidate(ctx, difficulty.CandidateSearch[shikakuCandidate]{
		Target: elo,
		Count:  shikakuMaxRounds * len(round),
		Build: func(candidate int) (shikakuCandidate, difficulty.Report, error) {
			mode := round[candidate%len(round)]
			rng := difficulty.EloRNG("shikaku", difficulty.CandidateSeed(seed, candidate), elo)
			puzzle, err := GeneratePuzzleSeeded(mode.Width, mode.Height, mode.MaxRectSize, rng)
			if err != nil {
				return shikakuCandidate{}, difficulty.Report{}, err
			}
			return shikakuCandidate{mode, puzzle}, scoreShikakuElo(elo, mode, puzzle), nil
		},
		Done: func(best difficulty.Report, next int) bool {
			if next%len(round) == 0 && difficulty.Within(best, elo, shikakuRetryTolerance) {
				return true
			}
			return difficulty.Within(best, elo, shikakuEloTolerance)
		},
	})
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return New(best.mode, best.puzzle), report, nil
}

func shikakuCandidateRectSize(maxRectSize, candidate, count int) int {
	if maxRectSize <= shikakuMinRectSize || count <= 1 {
		return maxRectSize
	}
	return maxRectSize - candidate*(maxRectSize-shikakuMinRectSize)/(count-1)
}

func scoreShikakuElo(target difficulty.Elo, mode ShikakuMode, puzzle Puzzle) difficulty.Report {
	grade := gradeShikakuLogic(puzzle)
	solutions := 1
	if !grade.Solved {
		solutions = countShikakuSolutions(puzzle, 2)
	}
	metrics := shikakuDifficultyMetrics(mode, puzzle, solutions)
	addLogicMetrics(metrics, grade)
	confidence := difficulty.ConfidenceHigh
	if solutions != 1 {
		confidence = difficulty.ConfidenceLow
	}
	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  shikakuActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

func shikakuDifficultyMetrics(mode ShikakuMode, puzzle Puzzle, solutions int) difficulty.Metrics {
	cells := puzzle.Width * puzzle.Height
	clueCount := len(puzzle.Clues)
	metrics := difficulty.Metrics{
		"width":          float64(puzzle.Width),
		"height":         float64(puzzle.Height),
		"cells":          float64(cells),
		"clue_count":     float64(clueCount),
		"max_rect_size":  float64(mode.MaxRectSize),
		"solution_count": float64(solutions),
	}
	if cells == 0 || clueCount == 0 {
		return metrics
	}
	totalCandidates := 0
	maxCandidates := 0
	for _, clue := range puzzle.Clues {
		n := len((&puzzle).CandidateRectanglesForClue(clue.ID))
		totalCandidates += n
		maxCandidates = max(maxCandidates, n)
	}
	metrics["average_rect_area"] = float64(cells) / float64(clueCount)
	metrics["clue_density"] = float64(clueCount) / float64(cells)
	metrics["candidate_count"] = float64(totalCandidates)
	metrics["average_candidates"] = float64(totalCandidates) / float64(clueCount)
	metrics["max_candidates"] = float64(maxCandidates)
	return metrics
}

var techniqueEffort = [techCount]float64{
	techSingle:        0.1,
	techOverlap:       1,
	techHidden:        1.5,
	techBlock:         4,
	techContradiction: 10,
}

func addLogicMetrics(metrics difficulty.Metrics, grade logicGrade) {
	difficulty.AddLogicMetrics(metrics, grade.Solved, int(grade.Hardest), techniqueNames[:], grade.Uses[:], techniqueEffort[:])
}

func shikakuActualElo(metrics difficulty.Metrics) difficulty.Elo {
	effort := 1.0
	if metrics["logic_solved"] == 1 {
		effort = difficulty.Normalize(math.Log(metrics["logic_effort"]), math.Log(shikakuMinEffort), math.Log(shikakuMaxEffort))
	}
	size := difficulty.Normalize(math.Sqrt(metrics["cells"]), 5, 12)
	score := shikakuSizeWeight*size + (1-shikakuSizeWeight)*effort
	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

const (
	shikakuSizeWeight     = 0.4
	shikakuMinEffort      = 0.5
	shikakuMaxEffort      = 22.0
	shikakuMinRectSize    = 4
	shikakuEloTolerance   = 20
	shikakuRetryTolerance = 40
	shikakuMaxRounds      = 4
)

func shikakuCandidateCount(mode ShikakuMode, elo difficulty.Elo) int {
	largest := eloBands[len(eloBands)-1]
	scale := float64(largest.Width*largest.Height) / float64(mode.Width*mode.Height)
	return int(math.Round(float64(difficulty.CandidateCount(elo)) * max(1, scale)))
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return generateShikakuElo(ctx, seed, elo, shikakuModesForElo(elo))
}

func shikakuModesForElo(elo difficulty.Elo) []ShikakuMode {
	var modes []ShikakuMode
	for _, band := range difficulty.NearestBands(elo, len(eloBands)) {
		modes = append(modes, eloBands[band])
	}
	return modes
}
