package takuzuplus

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/FelineStateMachine/puzzletea/games/takuzu"
)

func makeGrid4(rows ...string) grid {
	if len(rows) != 4 {
		panic("makeGrid4 requires exactly 4 rows")
	}
	g := make(grid, 4)
	for i, row := range rows {
		g[i] = []rune(row)
	}
	return g
}

func TestCanPlaceWithRelations(t *testing.T) {
	rels := newRelations(4)
	rels.Horizontal[0][0] = relationSame
	rels.Horizontal[0][1] = relationDiff

	g := makeGrid4(
		"0...",
		"....",
		"....",
		"....",
	)

	if canPlaceWithRelations(g, 4, 1, 0, oneCell, rels) {
		t.Fatal("expected same relation to reject opposite value")
	}
	if !canPlaceWithRelations(g, 4, 1, 0, zeroCell, rels) {
		t.Fatal("expected same relation to allow equal value")
	}

	g[0][1] = zeroCell
	if canPlaceWithRelations(g, 4, 2, 0, zeroCell, rels) {
		t.Fatal("expected opposite relation to reject equal value")
	}
	if !canPlaceWithRelations(g, 4, 2, 0, oneCell, rels) {
		t.Fatal("expected opposite relation to allow different value")
	}
}

func TestCountSolutionsWithRelations(t *testing.T) {
	g := makeGrid4(
		"001.",
		"1100",
		"1010",
		"0101",
	)
	rels := newRelations(4)
	rels.Horizontal[0][2] = relationSame

	if got := countSolutions(g.clone(), 4, 2, rels); got != 1 {
		t.Fatalf("countSolutions = %d, want 1", got)
	}
}

func TestGeneratePuzzle(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	complete := generateCompleteSeeded(6, rng)
	mode := eloBands[1]
	puzzle, provided, rels := generatePuzzleSeeded(complete, 6, 0.40, mode.profile, rng)

	if got := countSolutions(puzzle.clone(), 6, 2, rels); got != 1 {
		t.Fatalf("generated puzzle has %d solutions, want 1", got)
	}

	relationCount := 0
	for y, row := range rels.Horizontal {
		for x, rel := range row {
			if rel == relationNone {
				continue
			}
			relationCount++
			if want := relationForValues(complete[y][x], complete[y][x+1]); rel != want {
				t.Fatalf("horizontal relation (%d,%d) = %q, want %q", x, y, rel, want)
			}
		}
	}
	for y, row := range rels.Vertical {
		for x, rel := range row {
			if rel == relationNone {
				continue
			}
			relationCount++
			if want := relationForValues(complete[y][x], complete[y+1][x]); rel != want {
				t.Fatalf("vertical relation (%d,%d) = %q, want %q", x, y, rel, want)
			}
		}
	}
	if relationCount == 0 {
		t.Fatal("expected seeded Takuzu+ generation to emit at least one relation clue")
	}

	for y := range puzzle {
		for x := range puzzle[y] {
			isEmpty := puzzle[y][x] == emptyCell
			if isEmpty == provided[y][x] {
				t.Fatalf("provided mismatch at (%d,%d): empty=%v provided=%v", x, y, isEmpty, provided[y][x])
			}
		}
	}
}

func TestRelationChoiceScorePrefersMixedOverTwoProvided(t *testing.T) {
	profile := modeProfiles[0]
	complete := makeGrid4(
		"0011",
		"1100",
		"1010",
		"0101",
	)
	provided := [][]bool{
		{true, true, true, true},
		{true, true, false, true},
		{true, true, true, true},
		{true, true, true, true},
	}
	rels := newRelations(4)

	choices := additiveRelationChoices(complete, provided, rels, 4, profile)
	if len(choices) == 0 {
		t.Fatal("expected additive relation choices")
	}
	if choices[0].endpointClass != endpointOneProvided {
		t.Fatalf("top additive choice endpoint class = %d, want mixed(1)", choices[0].endpointClass)
	}
}

func TestRelationChoiceScorePrefersUnderrepresentedSymbolAndOrientation(t *testing.T) {
	profile := modeProfiles[3]
	provided := [][]bool{
		{true, true, true, true},
		{true, true, true, true},
		{true, true, true, true},
		{true, true, true, true},
	}
	rels := newRelations(4)
	rels.Horizontal[0][0] = relationSame
	rels.Horizontal[1][0] = relationSame
	metrics := analyzeRelations(rels, provided, 4)

	diffVertical := relationChoice{
		candidate:     relationCandidate{horizontal: false, x: 2, y: 0},
		endpointClass: endpointTwoProvided,
		symbol:        relationDiff,
	}
	diffVertical.score = relationChoiceScore(diffVertical, profile, metrics, 4)

	sameHorizontal := relationChoice{
		candidate:     relationCandidate{horizontal: true, x: 2, y: 2},
		endpointClass: endpointTwoProvided,
		symbol:        relationSame,
	}
	sameHorizontal.score = relationChoiceScore(sameHorizontal, profile, metrics, 4)

	if diffVertical.score <= sameHorizontal.score {
		t.Fatalf("expected underrepresented diff/vertical clue score %d to exceed same/horizontal score %d", diffVertical.score, sameHorizontal.score)
	}
}

func TestRelationChoiceScoreRespectsSpacingPenalty(t *testing.T) {
	profile := modeProfiles[0]
	provided := [][]bool{
		{true, true, true, true},
		{true, true, true, true},
		{true, true, true, true},
		{true, true, true, true},
	}
	rels := newRelations(4)
	rels.Horizontal[0][0] = relationSame
	metrics := analyzeRelations(rels, provided, 4)

	closeChoice := relationChoice{
		candidate:     relationCandidate{horizontal: true, x: 1, y: 0},
		endpointClass: endpointTwoProvided,
		symbol:        relationDiff,
	}
	closeChoice.score = relationChoiceScore(closeChoice, profile, metrics, 4)

	farChoice := relationChoice{
		candidate:     relationCandidate{horizontal: true, x: 2, y: 3},
		endpointClass: endpointTwoProvided,
		symbol:        relationDiff,
	}
	farChoice.score = relationChoiceScore(farChoice, profile, metrics, 4)

	if farChoice.score <= closeChoice.score {
		t.Fatalf("expected far clue score %d to exceed clustered clue score %d", farChoice.score, closeChoice.score)
	}
}

func TestGeneratePuzzleSeeded_ModeRelationBands(t *testing.T) {
	for i, mode := range eloBands {
		t.Run(fmt.Sprintf("%dx%d/%.2f", mode.Size, mode.Size, mode.Prefilled), func(t *testing.T) {
			rng := rand.New(rand.NewPCG(uint64(101+i), uint64(701+i)))
			complete := generateCompleteSeeded(mode.Size, rng)
			_, _, rels := generatePuzzleSeeded(complete, mode.Size, mode.Prefilled, mode.profile, rng)

			if count := rels.Count(); count < mode.profile.MinRelations || count > mode.profile.MaxRelations {
				t.Fatalf("relation count = %d, want %d..%d", count, mode.profile.MinRelations, mode.profile.MaxRelations)
			}
		})
	}
}

func TestSampledModeDistributionStaysNearProfile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping sampled distribution test in short mode")
	}

	sampleCounts := []int{4, 4, 4, 3, 2, 1, 0}
	for i, mode := range eloBands {
		samples := sampleCounts[i]
		if samples == 0 {
			continue
		}

		t.Run(fmt.Sprintf("%s-%d", fmt.Sprintf("%dx%d/%.2f", mode.Size, mode.Size, mode.Prefilled), samples), func(t *testing.T) {
			totalRelations := 0
			totalHorizontal := 0
			totalSame := 0

			for sample := range samples {
				rng := rand.New(rand.NewPCG(uint64(1000+i*37+sample), uint64(2000+i*41+sample)))
				complete := generateCompleteSeeded(mode.Size, rng)
				_, provided, rels := generatePuzzleSeeded(complete, mode.Size, mode.Prefilled, mode.profile, rng)
				metrics := analyzeRelations(rels, provided, mode.Size)
				totalRelations += metrics.Total
				totalHorizontal += metrics.HorizontalCount
				totalSame += metrics.SameCount
			}

			avgRelations := float64(totalRelations) / float64(samples)
			targetMid := float64(mode.profile.MinRelations+mode.profile.MaxRelations) / 2
			if diff := avgRelations - targetMid; diff < -2.0 || diff > 2.0 {
				t.Fatalf("average relations %.2f too far from target midpoint %.2f", avgRelations, targetMid)
			}

			if totalRelations >= 5 {
				horizontalRatio := float64(totalHorizontal) / float64(totalRelations)
				sameRatio := float64(totalSame) / float64(totalRelations)
				if horizontalRatio < 0.30 || horizontalRatio > 0.70 {
					t.Fatalf("horizontal ratio %.2f too skewed", horizontalRatio)
				}
				if sameRatio < 0.30 || sameRatio > 0.70 {
					t.Fatalf("same-symbol ratio %.2f too skewed", sameRatio)
				}
			}
		})
	}
}

func TestRemovalBreaksUniquenessMatchesCount(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 8))
	for _, size := range []int{6, 8} {
		complete := generateCompleteSeeded(size, rng)
		puzzle, _, rels := generatePuzzleSeeded(complete, size, 0.3, modeProfiles[len(modeProfiles)-1], rng)
		for y := range size {
			for x := range size {
				if puzzle[y][x] == emptyCell {
					continue
				}
				breaks := removalBreaksUniqueness(puzzle, size, rels, cellPos{x: x, y: y})
				saved := puzzle[y][x]
				puzzle[y][x] = emptyCell
				unique := countSolutions(puzzle, size, 2, rels) == 1
				puzzle[y][x] = saved
				if breaks == unique {
					t.Fatalf("size %d (%d,%d): breaks = %v but unique = %v", size, x, y, breaks, unique)
				}
			}
		}
	}
}

func TestPairSolverMatchesCountSolutions(t *testing.T) {
	rng := rand.New(rand.NewPCG(9, 10))
	for trial := range 40 {
		size := []int{4, 6, 8}[trial%3]
		complete := generateCompleteSeeded(size, rng)
		puzzle, _, rels := generatePuzzleSeeded(complete, size, 0.3, modeProfiles[trial%len(modeProfiles)], rng)
		// Blank a few more cells so some puzzles have several solutions.
		for range size {
			puzzle[rng.IntN(size)][rng.IntN(size)] = emptyCell
		}
		solver, _ := takuzu.AcquirePairSolver(size, rels)
		got := solver.Count(puzzle, 3)
		solver.Release()
		if want := countSolutions(puzzle.clone(), size, 3, rels); got != want {
			t.Fatalf("trial %d size %d: pair solver = %d, countSolutions = %d", trial, size, got, want)
		}
	}
}
