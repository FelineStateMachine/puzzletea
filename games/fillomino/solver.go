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

	// Decide completeness first: a region's exact size only matters once no
	// cell anywhere is left blank.
	complete := true
	for y := range height {
		for x := range width {
			if g[y][x] == 0 {
				complete = false
			}
		}
	}

	for y := range height {
		for x := range width {
			if g[y][x] == 0 || visited[y][x] {
				continue
			}

			comp := buildComponent(g, point{x: x, y: y}, visited)
			markComponentConflicts(g, comp, complete, conflicts)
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

func markComponentConflicts(g grid, comp component, assumeComplete bool, conflicts [][]bool) {
	size := len(comp.cells)
	value := comp.value
	if value <= 0 {
		for _, cell := range comp.cells {
			conflicts[cell.y][cell.x] = true
		}
		return
	}

	if size > value || reachableSize(g, comp, value) < value {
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

// reachableSize counts the cells the region could still grow into: itself
// plus every blank or same-valued cell connected to it, up to limit.
func reachableSize(g grid, comp component, limit int) int {
	if len(comp.frontier) == 0 || len(comp.cells)+len(comp.frontier) >= limit {
		return len(comp.cells) + len(comp.frontier)
	}
	width, height := len(g[0]), len(g)
	seen := make(map[point]struct{}, len(comp.cells)+len(comp.frontier))
	for _, cell := range comp.cells {
		seen[cell] = struct{}{}
	}
	queue := make([]point, 0, len(comp.frontier))
	for cell := range comp.frontier {
		seen[cell] = struct{}{}
		queue = append(queue, cell)
	}
	count := len(seen)
	for len(queue) > 0 && count < limit {
		curr := queue[0]
		queue = queue[1:]
		for _, next := range orthogonalNeighbors(curr, width, height) {
			if _, ok := seen[next]; ok {
				continue
			}
			if v := g[next.y][next.x]; v != 0 && v != comp.value {
				continue
			}
			seen[next] = struct{}{}
			count++
			queue = append(queue, next)
		}
	}
	return count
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

type localChecker struct {
	stamp  [][]int
	fstamp [][]int
	epoch  int
	fepoch int
	queue  []point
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

	reach := size
	for _, cell := range c.queue {
		c.fstamp[cell.y][cell.x] = reachMark
	}
	for head := 0; head < len(c.queue) && reach < value; head++ {
		for _, next := range neighbors4(c.queue[head], width, height) {
			if next.x < 0 || c.fstamp[next.y][next.x] == reachMark {
				continue
			}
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

func neighbors4(p point, width, height int) [4]point {
	n := [4]point{{p.x - 1, p.y}, {p.x + 1, p.y}, {p.x, p.y - 1}, {p.x, p.y + 1}}
	for i, q := range n {
		if q.x < 0 || q.y < 0 || q.x >= width || q.y >= height {
			n[i].x = -1
		}
	}
	return n
}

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
