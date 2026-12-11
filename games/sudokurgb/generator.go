package sudokurgb

import (
	"math/bits"
	"math/rand/v2"
)

type quotaState struct {
	row [gridSize][valueCount + 1]uint8
	col [gridSize][valueCount + 1]uint8
	box [gridSize][valueCount + 1]uint8

	openRow [gridSize]uint8
	openCol [gridSize]uint8
	openBox [gridSize]uint8
}

const allValuesMask uint8 = (1<<(valueCount+1) - 1) &^ 1

func take(house *[valueCount + 1]uint8, open *uint8, value int) {
	house[value]--
	if house[value] == 0 {
		*open &^= 1 << value
	}
}

func give(house *[valueCount + 1]uint8, open *uint8, value int) {
	house[value]++
	*open |= 1 << value
}

type pos struct{ x, y int }

func boxIndex(x, y int) int {
	return (y/3)*3 + (x / 3)
}

func buildQuotaState(g *grid) (quotaState, bool) {
	var state quotaState
	for i := range gridSize {
		for value := 1; value <= valueCount; value++ {
			state.row[i][value] = houseQuota
			state.col[i][value] = houseQuota
			state.box[i][value] = houseQuota
		}
		state.openRow[i] = allValuesMask
		state.openCol[i] = allValuesMask
		state.openBox[i] = allValuesMask
	}

	for y := range gridSize {
		for x := range gridSize {
			value := g[y][x].v
			if value == 0 {
				continue
			}
			if value < 1 || value > valueCount {
				return quotaState{}, false
			}

			box := boxIndex(x, y)
			if state.row[y][value] == 0 || state.col[x][value] == 0 || state.box[box][value] == 0 {
				return quotaState{}, false
			}

			take(&state.row[y], &state.openRow[y], value)
			take(&state.col[x], &state.openCol[x], value)
			take(&state.box[box], &state.openBox[box], value)
		}
	}

	return state, true
}

func placeValue(g *grid, state *quotaState, value, x, y int) {
	box := boxIndex(x, y)
	g[y][x].v = value
	take(&state.row[y], &state.openRow[y], value)
	take(&state.col[x], &state.openCol[x], value)
	take(&state.box[box], &state.openBox[box], value)
}

func clearValue(g *grid, state *quotaState, value, x, y int) {
	box := boxIndex(x, y)
	g[y][x].v = 0
	give(&state.row[y], &state.openRow[y], value)
	give(&state.col[x], &state.openCol[x], value)
	give(&state.box[box], &state.openBox[box], value)
}

func candidateMaskForCell(state *quotaState, x, y int) uint8 {
	return state.openRow[y] & state.openCol[x] & state.openBox[boxIndex(x, y)]
}

func countCandidateBits(mask uint8) int {
	return bits.OnesCount8(mask)
}

func findMostConstrainedEmptyCell(g *grid, state *quotaState) (x, y int, candidates uint8, found bool) {
	bestCount := valueCount + 1
	bestX, bestY := 0, 0
	for y := range gridSize {
		for x := range gridSize {
			if g[y][x].v != 0 {
				continue
			}

			mask := candidateMaskForCell(state, x, y)
			candidateCount := countCandidateBits(mask)
			if candidateCount == 0 {
				return x, y, 0, true
			}
			if !found || candidateCount < bestCount {
				found = true
				bestCount = candidateCount
				bestX, bestY = x, y
				candidates = mask
				if candidateCount == 1 {
					return bestX, bestY, candidates, true
				}
			}
		}
	}
	return bestX, bestY, candidates, found
}

func randomCandidateOrder(mask uint8, rng *rand.Rand) []int {
	values := make([]int, 0, valueCount)
	for value := 1; value <= valueCount; value++ {
		if mask&(1<<value) != 0 {
			values = append(values, value)
		}
	}
	rng.Shuffle(len(values), func(i, j int) {
		values[i], values[j] = values[j], values[i]
	})
	return values
}

func fillGridRec(g *grid, rng *rand.Rand, state *quotaState) bool {
	x, y, candidates, found := findMostConstrainedEmptyCell(g, state)
	if !found {
		return true
	}
	if candidates == 0 {
		return false
	}

	for _, value := range randomCandidateOrder(candidates, rng) {
		placeValue(g, state, value, x, y)
		if fillGridRec(g, rng, state) {
			return true
		}
		clearValue(g, state, value, x, y)
	}

	return false
}

func fillGridSeeded(g *grid, rng *rand.Rand) bool {
	state, ok := buildQuotaState(g)
	if !ok {
		return false
	}
	return fillGridRec(g, rng, &state)
}

var cellRowColBox = func() (rcb [cellCount][3]uint8) {
	for c := range cellCount {
		x, y := c%gridSize, c/gridSize
		rcb[c] = [3]uint8{uint8(y), uint8(x), uint8(boxIndex(x, y))}
	}
	return rcb
}()

type cellSet [2]uint64

func (s *cellSet) add(c int)            { s[c>>6] |= 1 << (c & 63) }
func (s *cellSet) remove(c int)         { s[c>>6] &^= 1 << (c & 63) }
func (s cellSet) and(o cellSet) cellSet { return cellSet{s[0] & o[0], s[1] & o[1]} }

func clueSet(g *grid) cellSet {
	var clues cellSet
	for y := range gridSize {
		for x := range gridSize {
			if g[y][x].v != 0 {
				clues.add(y*gridSize + x)
			}
		}
	}
	return clues
}

type swapIndex []cellSet

func newSwapIndex(solution *grid) swapIndex {
	var swaps swapIndex
	for y1 := range gridSize {
		for y2 := y1 + 1; y2 < gridSize; y2++ {
			for x1 := range gridSize {
				for x2 := x1 + 1; x2 < gridSize; x2++ {
					if y1/3 != y2/3 && x1/3 != x2/3 {
						continue
					}
					a, b := solution[y1][x1].v, solution[y1][x2].v
					if a == b || solution[y2][x1].v != b || solution[y2][x2].v != a {
						continue
					}
					var swap cellSet
					swap.add(y1*gridSize + x1)
					swap.add(y1*gridSize + x2)
					swap.add(y2*gridSize + x1)
					swap.add(y2*gridSize + x2)
					swaps = append(swaps, swap)
				}
			}
		}
	}
	return swaps
}

func (swaps swapIndex) freeWithout(c int, clues cellSet) bool {
	var want cellSet
	want.add(c)
	for _, swap := range swaps {
		if swap.and(clues) == want {
			return true
		}
	}
	return false
}

type searcher struct {
	state quotaState
	empty [cellCount]uint8
	n     int
}

func newSearcher(g *grid) (searcher, bool) {
	state, ok := buildQuotaState(g)
	if !ok {
		return searcher{}, false
	}
	s := searcher{state: state}
	for y := range gridSize {
		for x := range gridSize {
			if g[y][x].v == 0 {
				s.addEmpty(x, y)
			}
		}
	}
	return s, true
}

func (s *searcher) addEmpty(x, y int) {
	s.empty[s.n] = uint8(y*gridSize + x)
	s.n++
}

func (s *searcher) take(idx uint8, value int) {
	h := &cellRowColBox[idx]
	take(&s.state.row[h[0]], &s.state.openRow[h[0]], value)
	take(&s.state.col[h[1]], &s.state.openCol[h[1]], value)
	take(&s.state.box[h[2]], &s.state.openBox[h[2]], value)
}

func (s *searcher) give(idx uint8, value int) {
	h := &cellRowColBox[idx]
	give(&s.state.row[h[0]], &s.state.openRow[h[0]], value)
	give(&s.state.col[h[1]], &s.state.openCol[h[1]], value)
	give(&s.state.box[h[2]], &s.state.openBox[h[2]], value)
}

func (s *searcher) mask(idx uint8) uint8 {
	h := &cellRowColBox[idx]
	return s.state.openRow[h[0]] & s.state.openCol[h[1]] & s.state.openBox[h[2]]
}

func (s *searcher) count(k, limit int) int {
	if k == s.n {
		return 1
	}

	best, bestMask, bestCount := k, uint8(0), valueCount+1
	for i := k; i < s.n; i++ {
		mask := s.mask(s.empty[i])
		c := bits.OnesCount8(mask)
		if c < bestCount {
			best, bestMask, bestCount = i, mask, c
			if c <= 1 {
				break
			}
		}
	}
	if bestCount == 0 {
		return 0
	}
	s.empty[k], s.empty[best] = s.empty[best], s.empty[k]
	idx := s.empty[k]

	count := 0
	for value := 1; value <= valueCount; value++ {
		if bestMask&(1<<value) == 0 {
			continue
		}
		s.take(idx, value)
		count += s.count(k+1, limit-count)
		s.give(idx, value)
		if count >= limit {
			break
		}
	}
	return count
}

func countSolutions(g *grid, limit int) int {
	if limit <= 0 {
		return 0
	}
	s, ok := newSearcher(g)
	if !ok {
		return 0
	}
	return s.count(0, limit)
}

func (s *searcher) removalBreaksUniqueness(p pos, saved int) bool {
	idx := uint8(p.y*gridSize + p.x)
	s.give(idx, saved)
	others := s.mask(idx) &^ (1 << saved)
	found := false
	for value := 1; value <= valueCount && !found; value++ {
		if others&(1<<value) == 0 {
			continue
		}
		s.take(idx, value)
		found = s.count(0, 1) > 0
		s.give(idx, value)
	}
	s.take(idx, saved)
	return found
}

type emptyCounts struct {
	row, col, box [gridSize]int
}

func (e *emptyCounts) add(x, y int) {
	e.row[y]++
	e.col[x]++
	e.box[boxIndex(x, y)]++
}

func (e *emptyCounts) clueRemovalScore(x, y int) int {
	return e.row[y] + e.col[x] + e.box[boxIndex(x, y)]
}

func pickRemovalCandidateIndex(empties *emptyCounts, positions []pos, rng *rand.Rand) int {
	bestIndex := 0
	bestScore := empties.clueRemovalScore(positions[0].x, positions[0].y)
	for i := 1; i < len(positions); i++ {
		score := empties.clueRemovalScore(positions[i].x, positions[i].y)
		if score < bestScore || (score == bestScore && rng.IntN(2) == 0) {
			bestScore = score
			bestIndex = i
		}
	}
	return bestIndex
}

func digClues(g *grid, swaps swapIndex, positions []pos, empties *emptyCounts, filled, providedCount int, rng *rand.Rand) {
	search, _ := newSearcher(g)
	clues := clueSet(g)
	for len(positions) > 0 && filled > providedCount {
		idx := pickRemovalCandidateIndex(empties, positions, rng)
		p := positions[idx]
		positions[idx] = positions[len(positions)-1]
		positions = positions[:len(positions)-1]

		saved := g[p.y][p.x].v
		if swaps.freeWithout(p.y*gridSize+p.x, clues) || search.removalBreaksUniqueness(p, saved) {
			continue
		}
		clues.remove(p.y*gridSize + p.x)
		g[p.y][p.x].v = 0
		search.give(uint8(p.y*gridSize+p.x), saved)
		search.addEmpty(p.x, p.y)
		empties.add(p.x, p.y)
		filled--
	}
}

func collectFilledCells(g *grid) []cell {
	cells := make([]cell, 0, gridSize*gridSize)
	for y := range gridSize {
		for x := range gridSize {
			if g[y][x].v != 0 {
				cells = append(cells, g[y][x])
			}
		}
	}
	return cells
}

func GenerateProvidedCellsSeeded(providedCount int, rng *rand.Rand) []cell {
	bestCells := []cell{}
	bestCount := gridSize*gridSize + 1

	for range 96 {
		g := newGrid(nil)
		if !fillGridSeeded(&g, rng) {
			continue
		}

		positions := make([]pos, 0, gridSize*gridSize)
		for y := range gridSize {
			for x := range gridSize {
				positions = append(positions, pos{x: x, y: y})
			}
		}
		rng.Shuffle(len(positions), func(i, j int) {
			positions[i], positions[j] = positions[j], positions[i]
		})

		digClues(&g, newSwapIndex(&g), positions, &emptyCounts{}, gridSize*gridSize, providedCount, rng)

		cells := collectFilledCells(&g)
		if len(cells) == providedCount {
			return cells
		}
		if len(cells) < bestCount {
			bestCount = len(cells)
			bestCells = cells
		}
	}

	return bestCells
}
