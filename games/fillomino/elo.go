package fillomino

import (
	"context"
	"errors"
	"math"
	"math/rand/v2"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

func (m Mode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	search := fillominoSearch{ctx: ctx, mode: m, target: elo}
	var lastErr error
	for candidate := range fillominoCandidateCount {
		if err := search.walk(difficulty.EloRNG("fillomino", difficulty.CandidateSeed(seed, candidate), elo)); err != nil {
			lastErr = err
		}
		if search.done() {
			break
		}
	}
	if search.found && !search.within() && ctx.Err() == nil {
		search.climb(difficulty.EloRNG("fillomino", difficulty.CandidateSeed(seed, -1), elo))
	}
	if err := ctx.Err(); err != nil {
		return nil, difficulty.Report{}, err
	}
	if !search.found {
		if lastErr == nil {
			lastErr = errors.New("unable to generate Elo fillomino")
		}
		return nil, difficulty.Report{}, lastErr
	}
	g, err := New(m, search.best)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return g, search.report, nil
}

type fillominoSearch struct {
	ctx    context.Context
	mode   Mode
	target difficulty.Elo
	best   Puzzle
	report difficulty.Report
	found  bool
	grades int

	lastReport difficulty.Report
}

func (s *fillominoSearch) done() bool {
	return s.grades >= fillominoMaxGrades || difficulty.Within(s.report, s.target, fillominoEloTolerance) || s.ctx.Err() != nil
}

func (s *fillominoSearch) within() bool {
	return difficulty.Within(s.report, s.target, fillominoEloTolerance)
}

// climb fine-tunes the closest puzzle when the dig missed: one clue removal
// near the top band can move the grade by a lot, but each blank cell's clue
// restores a different amount, so stepping back and forth one clue at a time
// lands closer. Restoring a clue always keeps the solution unique; removing
// one is checked first.
func (s *fillominoSearch) climb(rng *rand.Rand) {
	solution := s.best.Solution
	current, currentReport := cloneGrid(s.best.Givens), s.report
	board := newLogicBoard(s.mode.Size, s.mode.Size)
	var cells []point
	for range fillominoClimbGrades {
		if s.within() || s.ctx.Err() != nil {
			return
		}
		harder := currentReport.ActualElo < s.target
		cells = cells[:0]
		for y := range current {
			for x := range current[y] {
				if (current[y][x] != 0) == harder {
					cells = append(cells, point{x: x, y: y})
				}
			}
		}
		if len(cells) == 0 {
			return
		}
		cell := cells[rng.IntN(len(cells))]
		next := cloneGrid(current)
		if harder {
			if !board.keepsUnique(next, s.mode.MaxRegion, cell, next[cell.y][cell.x], removalSearchBudget) {
				continue
			}
			next[cell.y][cell.x] = 0
		} else {
			next[cell.y][cell.x] = solution[cell.y][cell.x]
		}
		s.consider(next, solution)
		report := s.lastReport
		if difficulty.Gap(report, s.target) <= difficulty.Gap(currentReport, s.target)+fillominoClimbSlack {
			current, currentReport = next, report
		}
	}
}

func (s *fillominoSearch) consider(givens, solution grid) difficulty.Elo {
	s.grades++
	puzzle := Puzzle{Width: s.mode.Size, Height: s.mode.Size, Givens: givens, Solution: solution}
	report := fillominoDifficultyReport(s.target, s.mode, puzzle)
	s.lastReport = report
	if difficulty.BetterCandidate(report, s.report, s.target, s.found) {
		puzzle.Givens = cloneGrid(givens)
		s.best, s.report, s.found = puzzle, report, true
	}
	return report.ActualElo
}

func (s *fillominoSearch) walk(rng *rand.Rand) error {
	m, elo := s.mode, s.target
	solution, err := generateSolvedGrid(m.Size, m.Size, m.MaxRegion, rng)
	if err != nil {
		return err
	}
	givens := cloneGrid(solution)
	cells := m.Size * m.Size
	next := int(float64(cells) * (m.GivenRatio - fillominoRatioSpan*(fillominoBandFraction(elo)-fillominoGradeLead)))
	if next >= cells && s.consider(givens, solution) >= elo-fillominoEloTolerance {
		return nil
	}
	eloPerClue := float64(difficulty.SoftCapElo) / float64(len(eloBands)) / (fillominoRatioSpan * float64(cells))
	reverts, graded := 0, false
	removeClues(givens, m.MaxRegion, 0, rng, func(remaining int) (bool, bool) {
		if remaining > next {
			graded = false
			return true, true
		}
		actual := s.consider(givens, solution)
		switch {
		case actual > elo+fillominoEloTolerance:
			reverts++
			return false, reverts < fillominoMaxReverts && !s.done()
		case actual >= elo-fillominoEloTolerance:
			return true, false
		}
		graded = true
		next = remaining - max(1, int(fillominoSkipShare*float64(elo-actual)/eloPerClue))
		return true, !s.done()
	})
	if !graded && !s.done() {
		s.consider(givens, solution)
	}
	return nil
}

func fillominoBandFraction(elo difficulty.Elo) float64 {
	n := float64(len(eloBands))
	pos := difficulty.Score01(elo) * n
	return pos - min(math.Floor(pos), n-1)
}

const (
	fillominoRatioSpan      = 0.18
	fillominoGradeLead      = 0.4
	fillominoSkipShare      = 0.5
	fillominoMaxReverts     = 2
	fillominoMaxGrades      = 24
	fillominoCandidateCount = 4
	fillominoClimbGrades    = 12
	fillominoClimbSlack     = 40
	fillominoEloTolerance   = 20
	fillominoMinEffort      = 0.6
	fillominoMaxEffort      = 100
)

func fillominoDifficultyReport(target difficulty.Elo, mode Mode, puzzle Puzzle) difficulty.Report {
	grade := gradeLogicCapped(puzzle.Givens, mode.MaxRegion, fillominoMaxEffort)
	// A capped grade skips the solution count: the dig only removes clues
	// that keep the puzzle unique, and counting a puzzle this hard costs
	// far more than grading it.
	solutions := 1
	if !grade.Solved && !grade.Capped {
		solutions = countSolutions(puzzle.Givens, mode.MaxRegion, 2)
	}
	metrics := fillominoDifficultyMetrics(mode, puzzle, solutions)
	addLogicMetrics(metrics, grade)
	confidence := difficulty.ConfidenceHigh
	if solutions != 1 {
		confidence = difficulty.ConfidenceLow
	}
	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  fillominoActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

func fillominoDifficultyMetrics(mode Mode, puzzle Puzzle, solutions int) difficulty.Metrics {
	cells := puzzle.Width * puzzle.Height
	givens := 0
	maxRegionValue := 0
	for _, row := range puzzle.Givens {
		for _, value := range row {
			if value == 0 {
				continue
			}
			givens++
			maxRegionValue = max(maxRegionValue, value)
		}
	}
	return difficulty.Metrics{
		"width":            float64(puzzle.Width),
		"height":           float64(puzzle.Height),
		"cells":            float64(cells),
		"given_count":      float64(givens),
		"unknown_count":    float64(cells - givens),
		"given_ratio":      difficulty.Ratio(givens, cells),
		"max_region":       float64(mode.MaxRegion),
		"max_given_region": float64(maxRegionValue),
		"solution_count":   float64(solutions),
	}
}

var techniqueEffort = [techCount]float64{
	techComplete:      0.02,
	techSingle:        0.05,
	techExtend:        0.1,
	techJoin:          0.1,
	techFit:           0.05,
	techBottleneck:    0.3,
	techContradiction: 2,
}

func addLogicMetrics(metrics difficulty.Metrics, grade logicGrade) {
	difficulty.AddLogicMetrics(metrics, grade.Solved, int(grade.Hardest), techniqueNames[:], grade.Uses[:], techniqueEffort[:])
	if grade.Capped {
		metrics["logic_capped"] = 1
	}
}

func fillominoActualElo(metrics difficulty.Metrics) difficulty.Elo {
	// An unsolved or capped grade rates at the top.
	score := 1.0
	if metrics["logic_solved"] == 1 {
		score = difficulty.Normalize(math.Log(metrics["logic_effort"]), math.Log(fillominoMinEffort), math.Log(fillominoMaxEffort))
	}
	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return eloBands[difficulty.Band(elo, len(eloBands))].generateElo(ctx, seed, elo)
}
