package fillomino

import (
	"fmt"
	"math/rand/v2"
)

type Puzzle struct {
	Width    int
	Height   int
	Givens   grid
	Solution grid
}

type region struct {
	cells []point
	size  int
}

func GeneratePuzzleSeeded(width, height, maxRegion int, givenRatio float64, rng *rand.Rand) (Puzzle, error) {
	solution, err := generateSolvedGrid(width, height, maxRegion, rng)
	if err != nil {
		return Puzzle{}, err
	}
	givens := cloneGrid(solution)
	removeClues(givens, maxRegion, givenRatio, rng, nil)
	return Puzzle{Width: width, Height: height, Givens: givens, Solution: solution}, nil
}

func generateSolvedGrid(width, height, maxRegion int, rng *rand.Rand) (grid, error) {
	const maxAttempts = 12
	for range maxAttempts {
		if solution, _, err := generateSolution(width, height, maxRegion, rng); err == nil {
			return solution, nil
		}
	}
	return nil, fmt.Errorf("generate fillomino puzzle %dx%d: exceeded retry budget", width, height)
}

// generateSolution carves the board into random polyominoes. It grows each
// region from a random seed cell toward a random target size, then repairs
// every pair of touching equal-size regions by merging them (when the result
// still fits maxRegion) or cutting one along a random spanning tree into two
// connected pieces. Repair changes sizes only locally, so it converges in a
// few dozen steps on the boards the game uses.
func generateSolution(width, height, maxRegion int, rng *rand.Rand) (grid, []region, error) {
	t := newTiling(width, height)
	t.grow(maxRegion, rng)
	t.absorbSingletons(maxRegion, rng)
	if !t.repair(maxRegion, rng, repairBudgetPerCell*width*height) {
		return nil, nil, fmt.Errorf("unable to fill solved grid")
	}

	solution := newGrid(width, height)
	regions := make([]region, 0, len(t.regions))
	for _, cells := range t.regions {
		if len(cells) == 0 {
			continue
		}
		r := region{cells: make([]point, len(cells)), size: len(cells)}
		for i, c := range cells {
			p := point{x: c % width, y: c / width}
			r.cells[i] = p
			solution[p.y][p.x] = len(cells)
		}
		regions = append(regions, r)
	}
	return solution, regions, nil
}

const repairBudgetPerCell = 8

// tiling assigns every cell (flat index y*w+x) to a region id; regions[id]
// lists its cells and is emptied when the region is merged away.
type tiling struct {
	w, h    int
	id      []int
	regions [][]int
	nbuf    [4]int
}

func newTiling(w, h int) *tiling {
	t := &tiling{w: w, h: h, id: make([]int, w*h)}
	for i := range t.id {
		t.id[i] = -1
	}
	return t
}

func (t *tiling) neighbors(c int) []int {
	n := t.nbuf[:0]
	x, y := c%t.w, c/t.w
	if y > 0 {
		n = append(n, c-t.w)
	}
	if x+1 < t.w {
		n = append(n, c+1)
	}
	if y+1 < t.h {
		n = append(n, c+t.w)
	}
	if x > 0 {
		n = append(n, c-1)
	}
	return n
}

// grow seeds regions in random cell order and extends each by random
// frontier cells until it reaches its target size or runs out of room.
func (t *tiling) grow(maxRegion int, rng *rand.Rand) {
	var frontier []int
	for _, seed := range rng.Perm(len(t.id)) {
		if t.id[seed] >= 0 {
			continue
		}
		r := len(t.regions)
		target := 1 + rng.IntN(maxRegion)
		cells := []int{seed}
		t.id[seed] = r
		for len(cells) < target {
			frontier = frontier[:0]
			for _, c := range cells {
				for _, n := range t.neighbors(c) {
					if t.id[n] < 0 {
						frontier = append(frontier, n)
					}
				}
			}
			if len(frontier) == 0 {
				break
			}
			next := frontier[rng.IntN(len(frontier))]
			t.id[next] = r
			cells = append(cells, next)
		}
		t.regions = append(t.regions, cells)
	}
}

// absorbSingletons folds about half of the one-cell regions that growth
// leaves boxed in into a random neighbor with room to spare.
func (t *tiling) absorbSingletons(maxRegion int, rng *rand.Rand) {
	for r, cells := range t.regions {
		if len(cells) != 1 || rng.IntN(2) == 0 {
			continue
		}
		var hosts []int
		for _, n := range t.neighbors(cells[0]) {
			if h := t.id[n]; len(t.regions[h]) < maxRegion {
				hosts = append(hosts, h)
			}
		}
		if len(hosts) > 0 {
			t.merge(hosts[rng.IntN(len(hosts))], r)
		}
	}
}

// repair fixes touching equal-size regions until none remain or the step
// budget runs out.
func (t *tiling) repair(maxRegion int, rng *rand.Rand, budget int) bool {
	var conflicts [][2]int
	for range budget {
		conflicts = conflicts[:0]
		for c := range t.id {
			x, y := c%t.w, c/t.w
			if x+1 < t.w {
				conflicts = t.appendConflict(conflicts, c, c+1)
			}
			if y+1 < t.h {
				conflicts = t.appendConflict(conflicts, c, c+t.w)
			}
		}
		if len(conflicts) == 0 {
			return true
		}
		pair := conflicts[rng.IntN(len(conflicts))]
		a, b := pair[0], pair[1]
		size := len(t.regions[a])
		if 2*size <= maxRegion && (size == 1 || rng.IntN(2) == 0) {
			t.merge(a, b)
			continue
		}
		if rng.IntN(2) == 0 {
			a = b
		}
		t.split(a, rng)
	}
	return false
}

func (t *tiling) appendConflict(conflicts [][2]int, c, n int) [][2]int {
	a, b := t.id[c], t.id[n]
	if a != b && len(t.regions[a]) == len(t.regions[b]) {
		conflicts = append(conflicts, [2]int{a, b})
	}
	return conflicts
}

func (t *tiling) merge(a, b int) {
	for _, c := range t.regions[b] {
		t.id[c] = a
	}
	t.regions[a] = append(t.regions[a], t.regions[b]...)
	t.regions[b] = nil
}

// split cuts region r into two connected pieces: it builds a random BFS
// spanning tree and moves one random non-root subtree into a new region.
func (t *tiling) split(r int, rng *rand.Rand) {
	cells := t.regions[r]
	root := cells[rng.IntN(len(cells))]
	parent := map[int]int{root: -1}
	order := []int{root}
	for i := 0; i < len(order); i++ {
		ns := t.neighbors(order[i])
		rng.Shuffle(len(ns), func(a, b int) { ns[a], ns[b] = ns[b], ns[a] })
		for _, n := range ns {
			if _, seen := parent[n]; !seen && t.id[n] == r {
				parent[n] = order[i]
				order = append(order, n)
			}
		}
	}
	// Prefer cuts that leave both pieces with at least two cells, so splits
	// don't litter the board with singletons.
	sub := make(map[int]int, len(order))
	for i := len(order) - 1; i >= 0; i-- {
		c := order[i]
		sub[c]++
		if p := parent[c]; p >= 0 {
			sub[p] += sub[c]
		}
	}
	var cuts []int
	for _, c := range order[1:] {
		if sub[c] >= 2 && len(order)-sub[c] >= 2 {
			cuts = append(cuts, c)
		}
	}
	if len(cuts) == 0 {
		cuts = order[1:]
	}
	cut := cuts[rng.IntN(len(cuts))]
	moved := map[int]bool{cut: true}
	nr := len(t.regions)
	var keep, piece []int
	for _, c := range order {
		if moved[c] || moved[parent[c]] && parent[c] >= 0 {
			moved[c] = true
			t.id[c] = nr
			piece = append(piece, c)
		} else {
			keep = append(keep, c)
		}
	}
	t.regions[r] = keep
	t.regions = append(t.regions, piece)
}

// removalSearchBudget caps the search nodes per uniqueness check. Nearly every
// check that proves a clue removable finishes within 8 nodes; the rest of a
// larger budget went to searches that end up keeping the clue anyway.
const removalSearchBudget = 10

func removeClues(givens grid, maxRegion int, givenRatio float64, rng *rand.Rand, visit func(remaining int) (keep, more bool)) {
	width := len(givens[0])
	height := len(givens)
	target := int(float64(width*height) * givenRatio)
	target = max(target, 1)

	cells := make([]point, 0, width*height)
	for y := range height {
		for x := range width {
			if givens[y][x] != 0 {
				cells = append(cells, point{x: x, y: y})
			}
		}
	}
	rng.Shuffle(len(cells), func(i, j int) {
		cells[i], cells[j] = cells[j], cells[i]
	})

	checker := newUniquenessChecker(givens, maxRegion, cells)
	remaining := len(cells)
	for k, cell := range cells {
		if remaining <= target {
			break
		}
		if !checker.check(givens, k, removalSearchBudget) {
			continue
		}
		value := givens[cell.y][cell.x]
		givens[cell.y][cell.x] = 0
		keep, more := true, true
		if visit != nil {
			keep, more = visit(remaining - 1)
		}
		if keep {
			remaining--
		} else {
			givens[cell.y][cell.x] = value
		}
		if !more {
			return
		}
	}
}
