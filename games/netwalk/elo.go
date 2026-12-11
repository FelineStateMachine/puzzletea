package netwalk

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

func (band eloBand) generateElo(_ context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}

	mode := band.modeForElo(elo)
	var bestMode NetwalkMode
	var bestPuzzle Puzzle
	var bestReport difficulty.Report
	haveBest := false
	var lastErr error
	for candidate := range difficulty.CandidateCount(elo) {
		candidateMode := mode
		candidateMode.FillRatio += candidateFillOffset(candidate)
		puzzle, err := GenerateSeededWithDensity(candidateMode.Size, candidateMode.FillRatio, candidateMode.Profile, netwalkEloRNG(netwalkCandidateSeed(seed, candidate), elo))
		if err != nil {
			lastErr = err
			continue
		}
		report := netwalkDifficultyReport(elo, candidateMode, puzzle)
		if difficulty.BetterCandidate(report, bestReport, elo, haveBest) {
			bestMode = candidateMode
			bestPuzzle = puzzle
			bestReport = report
			haveBest = true
		}
	}
	if !haveBest {
		if lastErr == nil {
			lastErr = errors.New("unable to generate Elo netwalk")
		}
		return nil, difficulty.Report{}, lastErr
	}

	gamer, err := New(bestMode, bestPuzzle)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return gamer, bestReport, nil
}

// candidateFillOffset spreads candidates around the band's fill ratio, since
// puzzles at one fill ratio still vary in how much reasoning they need.
func candidateFillOffset(candidate int) float64 {
	step := float64((candidate+1)/2) * candidateFillStep
	if candidate%2 == 1 {
		return -step
	}
	return step
}

const candidateFillStep = 0.03

// modeForElo places the target within the band and picks the fill ratio at
// the same relative position between the band's MinFill and MaxFill.
func (band eloBand) modeForElo(elo difficulty.Elo) NetwalkMode {
	n := float64(len(eloBands))
	pos := difficulty.Score01(elo)*n - float64(difficulty.Band(elo, len(eloBands)))
	pos = math.Min(1, math.Max(0, pos))
	return NewMode(band.Size, band.MinFill+pos*(band.MaxFill-band.MinFill), band.Profile)
}

func netwalkEloRNG(seed string, elo difficulty.Elo) *rand.Rand {
	sum := sha256.Sum256([]byte("netwalk\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

func netwalkCandidateSeed(seed string, candidate int) string {
	if candidate == 0 {
		return seed
	}
	return seed + "\x00candidate:" + strconv.Itoa(candidate)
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
		"density":           safeFloatRatio(state.nonEmpty, puzzle.Size*puzzle.Size),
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

// netwalkActualElo rates a puzzle by how much a solver has to work out, not
// by the generator settings that produced it. The main term counts the
// orientations still open once the board edge and empty cells rule some out,
// beyond one per tile: a puzzle whose tiles each fit only one way rates 0.
// It is square-rooted so the first open choices weigh most; they are what
// turn a fixed picture into a puzzle, while a few more on a crowded board
// change little. The other terms add for long chains of forced moves and for
// tiles that neighbor-by-neighbor reasoning cannot settle.
func netwalkActualElo(metrics difficulty.Metrics) difficulty.Elo {
	score := 0.66*math.Sqrt(normalizeFloat(metrics["free_orientations"], 0, 240)) +
		0.20*normalizeFloat(metrics["deduction_passes"], 0, 10) +
		0.14*normalizeFloat(metrics["unresolved_tiles"], 0, 5)

	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

func normalizeFloat(value, low, high float64) float64 {
	if high <= low || value <= low {
		return 0
	}
	if value >= high {
		return 1
	}
	return (value - low) / (high - low)
}

func safeFloatRatio(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return eloBands[difficulty.Band(elo, len(eloBands))].generateElo(ctx, seed, elo)
}
