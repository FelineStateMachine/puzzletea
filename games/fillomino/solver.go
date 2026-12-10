package fillomino

import (
	"errors"
	"math"
)

var errInvalidGridEncoding = errors.New("invalid fillomino grid encoding")

type component struct {
	value    int
	cells    []point
	frontier map[point]struct{}
}

type validationResult struct {
	solved    bool
	conflicts [][]bool
}

func validateGridState(g grid) validationResult {
	height := len(g)
	width := 0
	if height > 0 {
		width = len(g[0])
	}

	conflicts := make([][]bool, height)
	for y := range height {
		conflicts[y] = make([]bool, width)
	}

	visited := make([][]bool, height)
	for y := range height {
		visited[y] = make([]bool, width)
	}

	complete := true
	for y := range height {
		for x := range width {
			if g[y][x] == 0 {
				complete = false
				continue
			}
			if visited[y][x] {
				continue
			}

			comp := buildComponent(g, point{x: x, y: y}, visited)
			markComponentConflicts(comp, complete, conflicts)
		}
	}

	solved := complete && !hasConflicts(conflicts)
	return validationResult{
		solved:    solved,
		conflicts: conflicts,
	}
}

func hasConflicts(conflicts [][]bool) bool {
	for y := range len(conflicts) {
		for x := range len(conflicts[y]) {
			if conflicts[y][x] {
				return true
			}
		}
	}
	return false
}

func buildComponent(g grid, start point, visited [][]bool) component {
	value := g[start.y][start.x]
	queue := []point{start}
	visited[start.y][start.x] = true
	comp := component{
		value:    value,
		frontier: make(map[point]struct{}),
	}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		comp.cells = append(comp.cells, curr)

		for _, next := range orthogonalNeighbors(curr, len(g[0]), len(g)) {
			switch {
			case g[next.y][next.x] == value && !visited[next.y][next.x]:
				visited[next.y][next.x] = true
				queue = append(queue, next)
			case g[next.y][next.x] == 0:
				comp.frontier[next] = struct{}{}
			}
		}
	}

	return comp
}

func markComponentConflicts(comp component, assumeComplete bool, conflicts [][]bool) {
	size := len(comp.cells)
	value := comp.value
	if value <= 0 {
		for _, cell := range comp.cells {
			conflicts[cell.y][cell.x] = true
		}
		return
	}

	if size > value || size+len(comp.frontier) < value {
		for _, cell := range comp.cells {
			conflicts[cell.y][cell.x] = true
		}
		for cell := range comp.frontier {
			conflicts[cell.y][cell.x] = true
		}
		return
	}

	if assumeComplete && size != value {
		for _, cell := range comp.cells {
			conflicts[cell.y][cell.x] = true
		}
	}
}

func orthogonalNeighbors(p point, width, height int) []point {
	neighbors := make([]point, 0, 4)
	if p.x > 0 {
		neighbors = append(neighbors, point{x: p.x - 1, y: p.y})
	}
	if p.x+1 < width {
		neighbors = append(neighbors, point{x: p.x + 1, y: p.y})
	}
	if p.y > 0 {
		neighbors = append(neighbors, point{x: p.x, y: p.y - 1})
	}
	if p.y+1 < height {
		neighbors = append(neighbors, point{x: p.x, y: p.y + 1})
	}
	return neighbors
}

func countSolutions(givens grid, maxValue, limit int) int {
	working := cloneGrid(givens)
	c := newLocalChecker(working)
	if limit <= 0 || !c.gridValid(working) {
		return 0
	}
	return c.search(working, maxValue, limit)
}

// removalKeepsUnique reports whether clearing cell, which holds value in the
// puzzle's unique solution, leaves the puzzle uniquely solvable. Any second
// solution after the removal must hold another value at cell, since with
// value there it would already solve the puzzle before the removal. So the
// check searches only for a solution with each other value at cell, which
// skips finding the intended solution again. A search that runs past budget
// nodes counts as ambiguous and keeps the clue.
func removalKeepsUnique(givens grid, maxValue int, cell point, value, budget int) bool {
	working := cloneGrid(givens)
	working[cell.y][cell.x] = 0
	c := newLocalChecker(working)
	c.budget = budget
	for other := 1; other <= maxValue; other++ {
		if other == value {
			continue
		}
		working[cell.y][cell.x] = other
		if !c.placementValid(working, cell) {
			continue
		}
		if c.search(working, maxValue, 1) > 0 {
			return false
		}
	}
	return true
}

// localChecker prunes the solution search. After a value is written at a
// cell it re-checks only the component holding that cell and the components
// next to it, which are the ones the write changes most. Every prune is sound
// (it never discards a state that has a completion) and each full grid is
// checked by validateGridState, so counts are exact.
type localChecker struct {
	stamp  [][]int // component cells visited in the current placement check
	fstamp [][]int // cells reached by the current component's growth bound
	epoch  int
	fepoch int
	queue  []point

	// nodes counts search calls. When budget is positive and nodes passes
	// it, search gives up and reports limit solutions, so callers treat an
	// unfinished search as ambiguous.
	nodes    int
	budget   int
	exceeded bool
}

func newLocalChecker(g grid) *localChecker {
	stamp := make([][]int, len(g))
	fstamp := make([][]int, len(g))
	for y := range stamp {
		stamp[y] = make([]int, len(g[y]))
		fstamp[y] = make([]int, len(g[y]))
	}
	return &localChecker{stamp: stamp, fstamp: fstamp, queue: make([]point, 0, len(g)*len(g[0]))}
}

func (c *localChecker) search(g grid, maxValue, limit int) int {
	c.nodes++
	if c.budget > 0 && c.nodes > c.budget {
		c.exceeded = true
		return limit
	}
	cell, candidates, ok := c.chooseNextCell(g, maxValue)
	if !ok {
		if validateGridState(g).solved {
			return 1
		}
		return 0
	}

	total := 0
	for _, value := range candidates {
		g[cell.y][cell.x] = value
		total += c.search(g, maxValue, limit-total)
		g[cell.y][cell.x] = 0
		if total >= limit {
			return total
		}
	}
	return total
}

func (c *localChecker) chooseNextCell(g grid, maxValue int) (point, []int, bool) {
	best := point{}
	var bestCandidates []int
	bestCount := math.MaxInt

	for y := range len(g) {
		for x := range len(g[y]) {
			if g[y][x] != 0 {
				continue
			}
			candidates := c.candidatesForCell(g, point{x: x, y: y}, maxValue)
			if len(candidates) == 0 {
				return point{x: x, y: y}, nil, true
			}
			if len(candidates) < bestCount {
				best, bestCandidates, bestCount = point{x: x, y: y}, candidates, len(candidates)
				if bestCount == 1 {
					return best, bestCandidates, true
				}
			}
		}
	}
	if bestCount == math.MaxInt {
		return point{}, nil, false
	}
	return best, bestCandidates, true
}

func (c *localChecker) candidatesForCell(g grid, cell point, maxValue int) []int {
	candidates := make([]int, 0, maxValue)
	for value := 1; value <= maxValue; value++ {
		g[cell.y][cell.x] = value
		if c.placementValid(g, cell) {
			candidates = append(candidates, value)
		}
		g[cell.y][cell.x] = 0
	}
	return candidates
}

// placementValid checks the component at cell and each neighboring
// component after a value was written at cell.
func (c *localChecker) placementValid(g grid, cell point) bool {
	c.epoch++
	if !c.componentValid(g, cell) {
		return false
	}
	for _, next := range neighbors4(cell, len(g[0]), len(g)) {
		if next.x < 0 || g[next.y][next.x] == 0 || c.stamp[next.y][next.x] == c.epoch {
			continue
		}
		if !c.componentValid(g, next) {
			return false
		}
	}
	return true
}

// componentValid checks the component containing start: it must not exceed
// its value, it must be able to reach its value by growing through empty
// cells, and with no empty neighbor it must be exactly its value. Cells it
// visits are stamped with the current epoch so a component shared by several
// neighbors is checked once.
//
// The growth bound counts every empty cell reachable through empty cells,
// not just the immediate frontier: a component can extend along a chain of
// empty cells, so a frontier-only bound wrongly prunes real solutions.
func (c *localChecker) componentValid(g grid, start point) bool {
	width, height := len(g[0]), len(g)
	value := g[start.y][start.x]
	epoch := c.epoch
	c.fepoch++
	reachMark := c.fepoch
	c.queue = append(c.queue[:0], start)
	c.stamp[start.y][start.x] = epoch
	size := 0
	for head := 0; head < len(c.queue); head++ {
		curr := c.queue[head]
		size++
		if size > value {
			return false
		}
		for _, next := range neighbors4(curr, width, height) {
			if next.x >= 0 && g[next.y][next.x] == value && c.stamp[next.y][next.x] != epoch {
				c.stamp[next.y][next.x] = epoch
				c.queue = append(c.queue, next)
			}
		}
	}

	// Grow from the component until the value is reachable or there is
	// nowhere left to grow.
	reach := size
	for _, cell := range c.queue {
		c.fstamp[cell.y][cell.x] = reachMark
	}
	for head := 0; head < len(c.queue) && reach < value; head++ {
		for _, next := range neighbors4(c.queue[head], width, height) {
			if next.x < 0 || c.fstamp[next.y][next.x] == reachMark {
				continue
			}
			// Growth passes through empty cells and may absorb other
			// components of the same value.
			if v := g[next.y][next.x]; v != 0 && v != value {
				continue
			}
			c.fstamp[next.y][next.x] = reachMark
			c.queue = append(c.queue, next)
			reach++
		}
	}
	return reach >= value
}

// neighbors4 returns the orthogonal neighbors of p; off-grid ones have x = -1.
func neighbors4(p point, width, height int) [4]point {
	n := [4]point{{p.x - 1, p.y}, {p.x + 1, p.y}, {p.x, p.y - 1}, {p.x, p.y + 1}}
	for i, q := range n {
		if q.x < 0 || q.y < 0 || q.x >= width || q.y >= height {
			n[i].x = -1
		}
	}
	return n
}

// gridValid checks every component of g.
func (c *localChecker) gridValid(g grid) bool {
	c.epoch++
	for y := range g {
		for x := range g[y] {
			if g[y][x] != 0 && c.stamp[y][x] != c.epoch && !c.componentValid(g, point{x: x, y: y}) {
				return false
			}
		}
	}
	return true
}
