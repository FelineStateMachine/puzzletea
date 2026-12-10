package nurikabe

import (
	"context"
	"math/rand/v2"
)

// makeUnique moves clues within their islands until solution is the only
// solution of the puzzle. Each round finds an alternate solution and moves
// clues onto cells that the alternate leaves as sea, which rules that
// alternate out while keeping solution valid. It gives up after maxRepairs
// rounds and returns the repaired puzzle and true only when uniqueness was
// proven.
func makeUnique(
	ctx context.Context,
	puzzle Puzzle,
	solution []cellState,
	nodeLimit, maxRepairs int,
	rng *rand.Rand,
) (Puzzle, bool, error) {
	w := puzzle.Width
	labels, sizes := solutionIslands(puzzle, solution)
	current := Puzzle{Width: w, Height: puzzle.Height, Clues: cloneClues(puzzle.Clues)}

	clueCell := make([]int, len(sizes))
	for i := range solution {
		if current.Clues[i/w][i%w] > 0 {
			clueCell[labels[i]] = i
		}
	}

	candidates := make([]int, 0, len(solution))
	moved := make([]bool, len(sizes))
	for round := 0; ; round++ {
		alt, _, err := findAlternateSolution(ctx, current, solution, nodeLimit)
		if err != nil {
			return Puzzle{}, false, err
		}
		if alt == nil {
			return current, true, nil
		}
		if round >= maxRepairs {
			return Puzzle{}, false, nil
		}

		// Move one clue per island the alternate disturbs. Any one move rules
		// the alternate out; moving them all also pins the other independent
		// ambiguities the alternate exposes, so fewer rounds are needed.
		candidates = candidates[:0]
		for i, v := range solution {
			if v == islandCell && alt[i] == seaCell {
				candidates = append(candidates, i)
			}
		}
		if len(candidates) == 0 {
			return Puzzle{}, false, nil
		}
		rng.Shuffle(len(candidates), func(a, b int) {
			candidates[a], candidates[b] = candidates[b], candidates[a]
		})
		for k := range moved {
			moved[k] = false
		}
		for _, target := range candidates {
			island := labels[target]
			if moved[island] {
				continue
			}
			moved[island] = true
			from := clueCell[island]
			current.Clues[from/w][from%w] = 0
			current.Clues[target/w][target%w] = sizes[island]
			clueCell[island] = target
		}
	}
}

// solutionIslands labels the island components of a flat solved grid.
func solutionIslands(puzzle Puzzle, solution []cellState) ([]int, []int) {
	w, h := puzzle.Width, puzzle.Height
	labels := make([]int, len(solution))
	for i := range labels {
		labels[i] = -1
	}
	var sizes []int
	queue := make([]int, 0, len(solution))
	for start, v := range solution {
		if v != islandCell || labels[start] >= 0 {
			continue
		}
		id := len(sizes)
		labels[start] = id
		queue = append(queue[:0], start)
		for head := 0; head < len(queue); head++ {
			p := queue[head]
			x, y := p%w, p/w
			for _, d := range dirs {
				nx, ny := x+d.x, y+d.y
				if nx < 0 || ny < 0 || nx >= w || ny >= h {
					continue
				}
				q := ny*w + nx
				if solution[q] == islandCell && labels[q] < 0 {
					labels[q] = id
					queue = append(queue, q)
				}
			}
		}
		sizes = append(sizes, len(queue))
	}
	return labels, sizes
}

func flattenGrid(g grid) []cellState {
	if len(g) == 0 {
		return nil
	}
	out := make([]cellState, 0, len(g)*len(g[0]))
	for _, row := range g {
		out = append(out, row...)
	}
	return out
}
