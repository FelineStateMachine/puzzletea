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
	const maxAttempts = 12
	for range maxAttempts {
		solution, _, err := generateSolution(width, height, maxRegion, rng)
		if err != nil {
			continue
		}

		// The full solution is uniquely solved, and removeClues only clears
		// a clue after proving the puzzle stays unique, so the result needs
		// no second count here.
		givens := buildStartingGivens(solution)
		givens = removeClues(givens, maxRegion, givenRatio, rng)

		return Puzzle{
			Width:    width,
			Height:   height,
			Givens:   givens,
			Solution: solution,
		}, nil
	}

	return Puzzle{}, fmt.Errorf("generate fillomino puzzle %dx%d: exceeded retry budget", width, height)
}

func generateSolution(width, height, maxRegion int, rng *rand.Rand) (grid, []region, error) {
	assigned := newGrid(width, height)
	used := make([][]bool, height)
	for y := range height {
		used[y] = make([]bool, width)
	}

	regions := make([]region, 0, width*height/2)
	budget := fillRegionsBudget
	if !fillRegions(assigned, used, &regions, maxRegion, rng, &budget) {
		return nil, nil, fmt.Errorf("unable to fill solved grid")
	}
	return assigned, regions, nil
}

// fillRegionsBudget caps the placements one fillRegions search may try.
// Dead-end tilings can make the backtracking exponential; giving up and
// letting the caller retry with fresh randomness is far cheaper.
const fillRegionsBudget = 5000

func fillRegions(solution grid, used [][]bool, regions *[]region, maxRegion int, rng *rand.Rand, budget *int) bool {
	start, ok := firstUnused(used)
	if !ok {
		return true
	}
	if *budget <= 0 {
		return false
	}
	*budget--

	candidates := rectangleCandidates(used, start, maxRegion, rng)
	for _, candidate := range candidates {
		if touchesEqualRegion(solution, candidate.cells, candidate.size) {
			continue
		}

		applyShape(solution, used, candidate.cells, candidate.size, true)
		*regions = append(*regions, candidate)
		if fillRegions(solution, used, regions, maxRegion, rng, budget) {
			return true
		}
		*regions = (*regions)[:len(*regions)-1]
		applyShape(solution, used, candidate.cells, candidate.size, false)
	}

	return false
}

func firstUnused(used [][]bool) (point, bool) {
	for y := range len(used) {
		for x := range len(used[y]) {
			if !used[y][x] {
				return point{x: x, y: y}, true
			}
		}
	}
	return point{}, false
}

func rectangleCandidates(used [][]bool, start point, maxRegion int, rng *rand.Rand) []region {
	height := len(used)
	width := len(used[0])

	var candidates []region
	for h := 1; start.y+h <= height; h++ {
		for w := 1; start.x+w <= width; w++ {
			size := w * h
			if size > maxRegion {
				break
			}
			cells := make([]point, 0, size)
			valid := true
			for y := start.y; y < start.y+h && valid; y++ {
				for x := start.x; x < start.x+w; x++ {
					if used[y][x] {
						valid = false
						break
					}
					cells = append(cells, point{x: x, y: y})
				}
			}
			if !valid {
				continue
			}
			candidates = append(candidates, region{cells: cells, size: size})
		}
	}
	rng.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})
	return candidates
}

func touchesEqualRegion(solution grid, shape []point, size int) bool {
	shapeCells := make(map[point]struct{}, len(shape))
	for _, cell := range shape {
		shapeCells[cell] = struct{}{}
	}

	for _, cell := range shape {
		for _, next := range orthogonalNeighbors(cell, len(solution[0]), len(solution)) {
			if _, ok := shapeCells[next]; ok {
				continue
			}
			if solution[next.y][next.x] == size {
				return true
			}
		}
	}

	return false
}

func applyShape(solution grid, used [][]bool, shape []point, size int, place bool) {
	value := 0
	if place {
		value = size
	}
	for _, cell := range shape {
		used[cell.y][cell.x] = place
		solution[cell.y][cell.x] = value
	}
}

func buildStartingGivens(solution grid) grid {
	return cloneGrid(solution)
}

// removalSearchBudget caps the search nodes one clue-removal check may use.
// Most checks finish in a handful of nodes, but about one in fifty on 12x12
// grids runs into the thousands and a few into the hundreds of thousands.
// Keeping those clues costs little difficulty and removes multi-second
// generation times.
const removalSearchBudget = 2000

func removeClues(givens grid, maxRegion int, givenRatio float64, rng *rand.Rand) grid {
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

	remaining := len(cells)
	for _, cell := range cells {
		if remaining <= target {
			break
		}
		if !removalKeepsUnique(givens, maxRegion, cell, givens[cell.y][cell.x], removalSearchBudget) {
			continue
		}
		givens[cell.y][cell.x] = 0
		remaining--
	}
	return givens
}
