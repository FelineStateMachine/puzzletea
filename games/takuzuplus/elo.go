package takuzuplus

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/games/takuzu"
)

func (t TakuzuPlusMode) generateElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, difficulty.Report{}, err
	}
	if err := ctx.Err(); err != nil {
		return nil, difficulty.Report{}, err
	}

	target := takuzuPlusPrefilledForElo(t, elo)
	rng := takuzuPlusEloRNG(seed, elo)
	var bestComplete, bestPuzzle grid
	var bestProvided [][]bool
	var bestRels relations
	var bestReport difficulty.Report
	for i := range takuzuPlusEloCandidates {
		if err := ctx.Err(); err != nil {
			return nil, difficulty.Report{}, err
		}
		prefilled := target + takuzuPlusPrefilledSpread*(float64(i)/(takuzuPlusEloCandidates-1)-0.5)
		complete := generateCompleteSeeded(t.Size, rng)
		puzzle, provided, rels := generatePuzzleSeeded(complete, t.Size, prefilled, t.profile, rng)
		report := scoreTakuzuPlusElo(elo, puzzle, provided, rels, target)
		if difficulty.BetterCandidate(report, bestReport, elo, i > 0) {
			bestComplete, bestPuzzle, bestProvided, bestRels, bestReport = complete, puzzle, provided, rels, report
		}
	}
	bestReport = steerTakuzuPlusElo(bestComplete, bestPuzzle, bestProvided, bestRels, bestReport, target, rng)

	gamer, err := New(t, bestPuzzle, bestProvided, bestRels)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return gamer, bestReport, nil
}

const takuzuPlusEloCandidates = 6

const takuzuPlusPrefilledSpread = 0.08

const (
	takuzuPlusEloTolerance = 40
	takuzuPlusSteerSteps   = 24

	takuzuPlusMaxSteerDensity = 0.66
)

func steerTakuzuPlusElo(
	complete, puzzle grid,
	provided [][]bool,
	rels relations,
	report difficulty.Report,
	targetPrefilled float64,
	rng *rand.Rand,
) difficulty.Report {
	if report.Metrics["solution_count"] != 1 {
		return report
	}
	size := len(puzzle)
	cells := make([]cellPos, 0, size*size)
	for range takuzuPlusSteerSteps {
		gap := eloGap(report)
		if gap <= takuzuPlusEloTolerance {
			break
		}
		addClue := report.ActualElo > report.TargetElo
		if addClue && report.Metrics["clue_density"] >= takuzuPlusMaxSteerDensity {
			break
		}
		cells = cells[:0]
		for y := range size {
			for x := range size {
				if provided[y][x] != addClue {
					cells = append(cells, cellPos{x, y})
				}
			}
		}
		rng.Shuffle(len(cells), func(i, j int) { cells[i], cells[j] = cells[j], cells[i] })

		moved := false
		for _, p := range cells {
			if !addClue && removalBreaksUniqueness(puzzle, size, rels, p) {
				continue
			}
			setClue(complete, puzzle, provided, p, addClue)
			next := scoreTakuzuPlusElo(report.TargetElo, puzzle, provided, rels, targetPrefilled)
			if eloGap(next) < gap {
				report, moved = next, true
				break
			}
			setClue(complete, puzzle, provided, p, !addClue)
		}
		if !moved {
			break
		}
	}
	return report
}

func setClue(complete, puzzle grid, provided [][]bool, p cellPos, given bool) {
	provided[p.y][p.x] = given
	puzzle[p.y][p.x] = emptyCell
	if given {
		puzzle[p.y][p.x] = complete[p.y][p.x]
	}
}

func eloGap(report difficulty.Report) int {
	gap := int(report.ActualElo) - int(report.TargetElo)
	return max(gap, -gap)
}

func takuzuPlusPrefilledForElo(base TakuzuPlusMode, elo difficulty.Elo) float64 {
	bands := len(eloBands)
	pos := difficulty.Score01(elo)*float64(bands) - float64(difficulty.Band(elo, bands))
	return base.Prefilled + takuzuPlusBandDensitySpan*(0.5-pos)
}

const takuzuPlusBandDensitySpan = 0.10

func takuzuPlusEloRNG(seed string, elo difficulty.Elo) *rand.Rand {
	sum := sha256.Sum256([]byte("takuzuplus\x00" + seed + "\x00" + strconv.Itoa(int(elo))))
	return rand.New(rand.NewPCG(
		binary.LittleEndian.Uint64(sum[0:8]),
		binary.LittleEndian.Uint64(sum[8:16]),
	))
}

func scoreTakuzuPlusElo(
	target difficulty.Elo,
	puzzle grid,
	provided [][]bool,
	rels relations,
	targetPrefilled float64,
) difficulty.Report {
	size := len(puzzle)
	solver := pairSolverFor(size, rels)
	defer pairSolvers[size].Put(solver)
	solutions := solver.Count(puzzle, 2)
	relationMetrics := analyzeRelations(rels, provided, size)
	metrics := takuzuPlusDifficultyMetrics(puzzle, provided, rels, targetPrefilled, solutions, relationMetrics)
	solver.AddLogicMetrics(puzzle, metrics)
	confidence := difficulty.ConfidenceHigh
	if solutions != 1 {
		confidence = difficulty.ConfidenceLow
	}

	return difficulty.Report{
		TargetElo:  target,
		ActualElo:  takuzuPlusActualElo(metrics),
		Confidence: confidence,
		Metrics:    metrics,
	}
}

func takuzuPlusDifficultyMetrics(
	puzzle grid,
	provided [][]bool,
	rels relations,
	targetPrefilled float64,
	solutions int,
	relationMetrics relationMetrics,
) difficulty.Metrics {
	size := len(puzzle)
	cells := size * size
	clues := 0
	for y := range provided {
		for x := range provided[y] {
			if provided[y][x] {
				clues++
			}
		}
	}
	empties := cells - clues
	relationCount := countRelations(rels)

	return difficulty.Metrics{
		"size":               float64(size),
		"cells":              float64(cells),
		"clue_count":         float64(clues),
		"empty_count":        float64(empties),
		"clue_density":       takuzuPlusRatio(clues, cells),
		"target_prefilled":   targetPrefilled,
		"solution_count":     float64(solutions),
		"relation_count":     float64(relationCount),
		"same_relations":     float64(relationMetrics.SameCount),
		"diff_relations":     float64(relationMetrics.DifferentCount),
		"horizontal_clues":   float64(relationMetrics.HorizontalCount),
		"vertical_clues":     float64(relationMetrics.VerticalCount),
		"occupied_regions":   float64(relationMetrics.OccupiedRegions),
		"min_relation_gap":   float64(relationMetrics.MinExistingGap),
		"one_endpoint_clues": float64(relationMetrics.EndpointCounts[endpointOneProvided]),
	}
}

func takuzuPlusActualElo(metrics difficulty.Metrics) difficulty.Elo {
	technique, effort := takuzu.LogicDifficulty(metrics)
	score := 0.25*takuzuPlusNormalize(metrics["size"], 6, 14) +
		0.08*(1-takuzuPlusNormalize(metrics["clue_density"], 0.28, 0.52)) +
		0.10*technique +
		0.50*effort +
		0.04*takuzuPlusNormalize(metrics["relation_count"], 2, 18) +
		0.03*takuzuPlusNormalize(metrics["occupied_regions"], 1, 4)

	return difficulty.ClampElo(difficulty.Elo(math.Round(score * float64(difficulty.SoftCapElo))))
}

func takuzuPlusNormalize(value, low, high float64) float64 {
	if high <= low || value <= low {
		return 0
	}
	if value >= high {
		return 1
	}
	return (value - low) / (high - low)
}

func takuzuPlusRatio(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

func spawnElo(ctx context.Context, seed string, elo difficulty.Elo) (game.Gamer, difficulty.Report, error) {
	return eloBands[difficulty.Band(elo, len(eloBands))].generateElo(ctx, seed, elo)
}
