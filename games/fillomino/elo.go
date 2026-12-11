package fillomino

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

func (m Mode) generateElo(_ context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	search := fillominoSearch{mode: m, target: elo}
	var lastErr error
	for candidate := range fillominoCandidateCount {
		if err := search.walk(fillominoEloRNG(fillominoCandidateSeed(seed, candidate), elo)); err != nil {
			lastErr = err
		}
		if search.done() {
			break
		}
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
	mode   Mode
	target difficulty.Elo
	best   Puzzle
	report difficulty.Report
	found  bool
	grades int
}

func (s *fillominoSearch) done() bool {
	return s.grades >= fillominoMaxGrades || fillominoCloseEnough(s.report, s.target)
}

func (s *fillominoSearch) consider(givens, solution grid) difficulty.Elo {
	s.grades++
	puzzle := Puzzle{Width: s.mode.Size, Height: s.mode.Size, Givens: givens, Solution: solution}
	report := fillominoDifficultyReport(s.target, s.mode, puzzle)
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

func fillominoCloseEnough(report difficulty.Report, elo difficulty.Elo) bool {
	delta := report.ActualElo - elo
	return report.Confidence == difficulty.ConfidenceHigh && delta >= -fillominoEloTolerance && delta <= fillominoEloTolerance
}

const (
	fillominoRatioSpan      = 0.18
	fillominoGradeLead      = 0.4
	fillominoSkipShare      = 0.5
	fillominoMaxReverts     = 2
	fillominoMaxGrades      = 24
	fillominoCandidateCount = 4
	fillominoEloTolerance   = 20
	fillominoMinEffort      = 0.6
	fillominoMaxEffort      = 100
)

func fillominoEloRNG(seed string, elo difficulty.Elo) *rand.Rand {
	sum := sha256.Sum256([]byte("fillomino\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

func fillominoCandidateSeed(seed string, candidate int) string {
	if candidate == 0 {
		return seed
	}
	return seed + "\x00candidate:" + strconv.Itoa(candidate)
}

func fillominoDifficultyReport(target difficulty.Elo, mode Mode, puzzle Puzzle) difficulty.Report {
	grade := gradeLogic(puzzle.Givens, mode.MaxRegion)
	solutions := 1
	if !grade.Solved {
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
		"given_ratio":      fillominoRatio(givens, cells),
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
	solved := 0.0
	if grade.Solved {
		solved = 1
	}
	effort := 0.0
	for t := range techCount {
		effort += techniqueEffort[t] * float64(grade.Uses[t])
		metrics["uses_"+techniqueNames[t]] = float64(grade.Uses[t])
	}
	metrics["logic_solved"] = solved
	metrics["hardest_technique"] = float64(grade.Hardest)
	metrics["logic_effort"] = effort
}

func fillominoActualElo(metrics difficulty.Metrics) difficulty.Elo {
	score := 1.0
	if metrics["logic_solved"] == 1 {
		score = fillominoNormalize(math.Log(metrics["logic_effort"]), math.Log(fillominoMinEffort), math.Log(fillominoMaxEffort))
	}
	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

func fillominoNormalize(value, low, high float64) float64 {
	if high <= low || value <= low {
		return 0
	}
	if value >= high {
		return 1
	}
	return (value - low) / (high - low)
}

func fillominoRatio(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return eloBands[difficulty.Band(elo, len(eloBands))].generateElo(ctx, seed, elo)
}
