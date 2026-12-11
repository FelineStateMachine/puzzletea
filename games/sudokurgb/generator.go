package sudokurgb

import (
	"math/bits"
	"math/rand/v2"
)

type quotaState struct {
	row [gridSize][valueCount + 1]uint8
	col [gridSize][valueCount + 1]uint8
	box [gridSize][valueCount + 1]uint8

	// open*[i] has bit v set while house i still has quota for value v, so a
	// cell's candidates are one AND of three masks.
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

// cellRowColBox maps a flat cell index, y*gridSize+x, to its row, column and
// box number.
var cellRowColBox = func() (rcb [cellCount][3]uint8) {
	for c := range cellCount {
		x, y := c%gridSize, c/gridSize
		rcb[c] = [3]uint8{uint8(y), uint8(x), uint8(boxIndex(x, y))}
	}
	return rcb
}()

// searcher counts solutions over flat arrays: the quota state plus the list
// of empty cells, so each node scans only open cells.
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

// count returns min(solutions, limit) for the empty cells from k on. The
// result does not depend on search order.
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

// removalBreaksUniqueness reports whether clearing the clue at p, which holds
// saved, would give the puzzle a second solution. The puzzle before removal
// has exactly one solution, the full grid, so any extra solution after
// removal must hold a different value at p. Searching for one with p forced
// to each other value is equivalent to countSolutions(g, 2) != 1 on the
// cleared puzzle but fails fast, because the forced value usually contradicts
// nearby clues at once. s holds the puzzle before removal and is left as is.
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

// emptyCounts tracks the empty cells of each row, column and box while clues
// are removed.
type emptyCounts struct {
	row, col, box [gridSize]int
}

func (e *emptyCounts) add(x, y int) {
	e.row[y]++
	e.col[x]++
	e.box[boxIndex(x, y)]++
}

// clueRemovalScore counts the empty cells sharing a row, column or box with
// the filled cell at (x, y); a cell in both counts twice.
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

		search, _ := newSearcher(&g)
		var empties emptyCounts
		filled := gridSize * gridSize
		for len(positions) > 0 && filled > providedCount {
			idx := pickRemovalCandidateIndex(&empties, positions, rng)
			p := positions[idx]
			positions[idx] = positions[len(positions)-1]
			positions = positions[:len(positions)-1]

			saved := g[p.y][p.x].v
			if search.removalBreaksUniqueness(p, saved) {
				continue
			}
			g[p.y][p.x].v = 0
			search.give(uint8(p.y*gridSize+p.x), saved)
			search.addEmpty(p.x, p.y)
			empties.add(p.x, p.y)
			filled--
		}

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
