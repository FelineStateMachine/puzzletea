package netwalk

import (
	"context"
	"errors"
	"math"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

type netwalkCandidate struct {
	mode   NetwalkMode
	puzzle Puzzle
}

var errSolvedScramble = errors.New("unable to generate Elo netwalk")

func (band eloBand) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	mode := band.modeForElo(elo)
	best, report, err := difficulty.SelectBestCandidate(ctx, difficulty.CandidateSearch[netwalkCandidate]{
		Target: elo,
		Count:  candidatesPerRequest * difficulty.CandidateCount(elo),
		Build: func(candidate int) (netwalkCandidate, difficulty.Report, error) {
			candidateMode := mode
			candidateMode.FillRatio += candidateFillOffset(candidate)
			rng := difficulty.EloRNG("netwalk", difficulty.CandidateSeed(seed, candidate), elo)
			puzzle := buildTreePuzzle(candidateMode.Size, targetActiveFromFillRatio(candidateMode.Size, candidateMode.FillRatio), candidateMode.Profile, rng)
			scramblePuzzle(&puzzle, rng)
			if analyzePuzzle(puzzle).solved {
				return netwalkCandidate{}, difficulty.Report{}, errSolvedScramble
			}
			return netwalkCandidate{candidateMode, puzzle}, netwalkDifficultyReport(elo, candidateMode, puzzle), nil
		},
		// Only a board that would win needs the costly uniqueness proof.
		Accept: func(c netwalkCandidate, report difficulty.Report) bool {
			return report.Metrics["unresolved_tiles"] <= 0 || countSolutions(c.puzzle, 2) == 1
		},
		Done: func(best difficulty.Report, _ int) bool {
			return difficulty.Within(best, elo, 10)
		},
	})
	if err != nil {
		return nil, difficulty.Report{}, err
	}

	report.Metrics["solution_count"] = 1
	gamer, err := New(best.mode, best.puzzle)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return gamer, report, nil
}

func candidateFillOffset(candidate int) float64 {
	candidate %= fillOffsetCycle
	step := float64((candidate+1)/2) * candidateFillStep
	if candidate%2 == 1 {
		return -step
	}
	return step
}

const (
	candidatesPerRequest = 6
	fillOffsetCycle      = 5
	candidateFillStep    = 0.03
)

func (band eloBand) modeForElo(elo difficulty.Elo) NetwalkMode {
	n := float64(len(eloBands))
	pos := difficulty.Score01(elo)*n - float64(difficulty.Band(elo, len(eloBands)))
	pos = math.Min(1, math.Max(0, pos))
	return NewMode(band.Size, band.MinFill+pos*(band.MaxFill-band.MinFill), band.Profile)
}

func netwalkDifficultyReport(target difficulty.Elo, mode NetwalkMode, puzzle Puzzle) difficulty.Report {
	metrics := netwalkDifficultyMetrics(mode, puzzle)
	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  netwalkActualElo(metrics),
		Confidence: difficulty.ConfidenceMedium,
		Metrics:    metrics,
	}
}

func netwalkDifficultyMetrics(mode NetwalkMode, puzzle Puzzle) difficulty.Metrics {
	state := analyzePuzzle(puzzle)
	deduction := deducePuzzle(puzzle)
	metrics := difficulty.Metrics{
		"size":              float64(puzzle.Size),
		"cells":             float64(puzzle.Size * puzzle.Size),
		"active_tiles":      float64(state.nonEmpty),
		"density":           difficulty.Ratio(state.nonEmpty, puzzle.Size*puzzle.Size),
		"target_density":    mode.FillRatio,
		"connected_tiles":   float64(state.connected),
		"dangling_edges":    float64(state.dangling),
		"locked_tiles":      float64(state.locked),
		"free_orientations": float64(deduction.initialChoices - state.nonEmpty),
		"deduction_passes":  float64(deduction.passes),
		"unresolved_tiles":  float64(deduction.unresolved),
	}

	for y := range puzzle.Size {
		for x := range puzzle.Size {
			t := puzzle.Tiles[y][x]
			if !isActive(t) {
				continue
			}
			switch degree(t.BaseMask) {
			case 1:
				metrics["leaf_tiles"]++
			case 2:
				if t.BaseMask == north|south || t.BaseMask == east|west {
					metrics["straight_tiles"]++
				} else {
					metrics["elbow_tiles"]++
				}
			case 3:
				metrics["tee_tiles"]++
			case 4:
				metrics["cross_tiles"]++
			}
		}
	}
	return metrics
}

func netwalkActualElo(metrics difficulty.Metrics) difficulty.Elo {
	score := 0.66*math.Sqrt(difficulty.Normalize(metrics["free_orientations"], 0, 240)) +
		0.20*difficulty.Normalize(metrics["deduction_passes"], 0, 10) +
		0.14*difficulty.Normalize(metrics["unresolved_tiles"], 0, 5)

	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return eloBands[difficulty.Band(elo, len(eloBands))].generateElo(ctx, seed, elo)
}
