package shikaku

import (
	"errors"
	"math/rand/v2"
)

const maxGenerateAttempts = 100

type genRect struct {
	x, y, w, h int
}

type dim struct {
	w, h int
}

type templateCacheKey struct {
	x, y    int
	maxW    int
	maxH    int
	maxArea int
}

type partitionSearchState struct {
	templateCache map[templateCacheKey][]dim
	// failedStates holds occupancy masks known to have no partition. The
	// mask is the whole search state: anchor, bounds and remaining area all
	// follow from it, and two states that differ anywhere can differ in
	// outcome.
	failedStates map[string]bool
	mask         []byte
}

// occupancyKey packs the grid's covered cells into a bitmask string.
func (s *partitionSearchState) occupancyKey(grid [][]int, width, height int) string {
	n := (width*height + 7) / 8
	if cap(s.mask) < n {
		s.mask = make([]byte, n)
	}
	mask := s.mask[:n]
	clear(mask)
	i := 0
	for y := range height {
		for x := range width {
			if grid[y][x] != -1 {
				mask[i/8] |= 1 << (i % 8)
			}
			i++
		}
	}
	return string(mask)
}

// GeneratePuzzleSeeded creates a Shikaku puzzle with a deterministic RNG.
// It prefers puzzles with exactly one solution; if none turns up within the
// attempt budget it returns the last valid puzzle rather than failing.
func GeneratePuzzleSeeded(width, height, maxRectSize int, rng *rand.Rand) (Puzzle, error) {
	var fallback *Puzzle
	for range maxGenerateAttempts {
		p := tryGenerate(width, height, maxRectSize, rng)
		if p == nil {
			continue
		}
		if p.hasUniqueSolution() {
			return *p, nil
		}
		fallback = p
	}
	if fallback != nil {
		return *fallback, nil
	}
	return Puzzle{}, errors.New("failed to generate shikaku puzzle after maximum attempts")
}

func (p *Puzzle) hasUniqueSolution() bool {
	n := countShikakuSolutions(*p, 2)
	return n == 1
}

func tryGenerate(width, height, maxRectSize int, rng *rand.Rand) *Puzzle {
	grid := make([][]int, height)
	for y := range height {
		grid[y] = make([]int, width)
		for x := range width {
			grid[y][x] = -1
		}
	}

	partitions := make([]genRect, 0, width*height/2)
	if !partitionGrid(grid, width, height, maxRectSize, &partitions, rng) {
		return nil
	}

	for range cluePlacementAttempts {
		p := placeClues(width, height, partitions, rng)
		if p == nil || p.hasUniqueSolution() {
			return p
		}
	}
	return placeClues(width, height, partitions, rng)
}

const cluePlacementAttempts = 8

func placeClues(width, height int, partitions []genRect, rng *rand.Rand) *Puzzle {
	clues := make([]Clue, len(partitions))
	allSingles := true
	for i, r := range partitions {
		cx := r.x + rng.IntN(r.w)
		cy := r.y + rng.IntN(r.h)
		area := r.w * r.h
		if area > 1 {
			allSingles = false
		}
		clues[i] = Clue{
			ID:    i,
			X:     cx,
			Y:     cy,
			Value: area,
		}
	}
	if allSingles {
		return nil
	}

	return &Puzzle{
		Width:  width,
		Height: height,
		Clues:  clues,
	}
}

func isAnchorCell(grid [][]int, x, y int) bool {
	if grid[y][x] != -1 {
		return false
	}
	if x > 0 && grid[y][x-1] == -1 {
		return false
	}
	if y > 0 && grid[y-1][x] == -1 {
		return false
	}
	return true
}

func anchorExtents(grid [][]int, x, y, width, height int) (maxW, maxH int) {
	maxW = 0
	for cx := x; cx < width && grid[y][cx] == -1; cx++ {
		maxW++
	}
	maxH = 0
	for cy := y; cy < height && grid[cy][x] == -1; cy++ {
		maxH++
	}
	return maxW, maxH
}

func candidateTemplatesForAnchor(
	state *partitionSearchState,
	x,
	y,
	maxW,
	maxH,
	maxRectSize int,
) []dim {
	key := templateCacheKey{
		x:       x,
		y:       y,
		maxW:    maxW,
		maxH:    maxH,
		maxArea: maxRectSize,
	}
	if templates, ok := state.templateCache[key]; ok {
		return templates
	}

	templates := make([]dim, 0, maxW*maxH)
	for w := 1; w <= maxW; w++ {
		for h := 1; h <= maxH; h++ {
			if w*h > maxRectSize {
				continue
			}
			templates = append(templates, dim{w: w, h: h})
		}
	}

	state.templateCache[key] = templates
	return templates
}

func selectMostConstrainedAnchor(
	grid [][]int,
	width,
	height,
	maxRectSize int,
	state *partitionSearchState,
) (x, y, maxW, maxH int, candidates []dim, found bool) {
	bestCount := width*height + 1
	bestX, bestY := -1, -1
	bestW, bestH := 0, 0

	for y := range height {
		for x := range width {
			if !isAnchorCell(grid, x, y) {
				continue
			}

			curW, curH := anchorExtents(grid, x, y, width, height)
			templates := candidateTemplatesForAnchor(state, x, y, curW, curH, maxRectSize)
			valid := make([]dim, 0, len(templates))
			for _, c := range templates {
				if fits(grid, x, y, c.w, c.h) {
					valid = append(valid, c)
				}
			}

			if len(valid) == 0 {
				return x, y, curW, curH, nil, true
			}
			if len(valid) < bestCount {
				bestCount = len(valid)
				bestX, bestY = x, y
				bestW, bestH = curW, curH
				candidates = valid
				found = true
			}
			if bestCount == 1 {
				return bestX, bestY, bestW, bestH, candidates, true
			}
		}
	}

	if !found {
		return 0, 0, 0, 0, nil, false
	}
	return bestX, bestY, bestW, bestH, candidates, true
}

func partitionGrid(grid [][]int, width, height, maxRectSize int, partitions *[]genRect, rng *rand.Rand) bool {
	state := partitionSearchState{
		templateCache: make(map[templateCacheKey][]dim, width*height),
		failedStates:  make(map[string]bool, width*height),
	}
	return partitionGridRec(grid, width, height, maxRectSize, partitions, rng, &state)
}

func partitionGridRec(
	grid [][]int,
	width,
	height,
	maxRectSize int,
	partitions *[]genRect,
	rng *rand.Rand,
	state *partitionSearchState,
) bool {
	x, y, _, _, candidates, found := selectMostConstrainedAnchor(
		grid,
		width,
		height,
		maxRectSize,
		state,
	)
	if !found {
		return true
	}

	failKey := state.occupancyKey(grid, width, height)
	if state.failedStates[failKey] {
		return false
	}
	if len(candidates) == 0 {
		state.failedStates[failKey] = true
		return false
	}

	order := make([]dim, len(candidates))
	copy(order, candidates)
	rng.Shuffle(len(order), func(i, j int) {
		order[i], order[j] = order[j], order[i]
	})

	id := len(*partitions)
	for _, c := range order {
		place(grid, x, y, c.w, c.h, id)
		*partitions = append(*partitions, genRect{x, y, c.w, c.h})

		if partitionGridRec(
			grid,
			width,
			height,
			maxRectSize,
			partitions,
			rng,
			state,
		) {
			return true
		}

		*partitions = (*partitions)[:len(*partitions)-1]
		clearGrid(grid, x, y, c.w, c.h)
	}

	state.failedStates[failKey] = true
	return false
}

func fits(grid [][]int, x, y, w, h int) bool {
	for dy := range h {
		for dx := range w {
			if grid[y+dy][x+dx] != -1 {
				return false
			}
		}
	}
	return true
}

func place(grid [][]int, x, y, w, h, id int) {
	for dy := range h {
		for dx := range w {
			grid[y+dy][x+dx] = id
		}
	}
}

func clearGrid(grid [][]int, x, y, w, h int) {
	for dy := range h {
		for dx := range w {
			grid[y+dy][x+dx] = -1
		}
	}
}
