package takuzu

import "math/rand/v2"

type cellPos struct{ x, y int }

// completeGridNodeBudget caps one randomized search for a complete grid.
// Backtracking search has heavy-tailed run times: most runs finish fast and a
// few take orders of magnitude longer, and restarting with fresh random
// choices cuts that tail (Gomes, Selman, Crato and Kautz, "Heavy-Tailed
// Phenomena in Satisfiability and Constraint Satisfaction Problems", 2000).
const completeGridNodeBudget = 4096

func generateCompleteSeeded(size int, rng *rand.Rand) grid {
	if size <= 0 || size%2 != 0 || size > maxSolverSize {
		panic("takuzu: grid size must be even and at most 16")
	}
	solver := acquireLineSolver(size)
	defer releaseLineSolver(solver)
	var st solverState
	for {
		st = solverState{dirtyRows: solver.full, dirtyCols: solver.full}
		budget := completeGridNodeBudget
		if solver.randomSolution(&st, rng, &budget) {
			break
		}
		if budget > 0 {
			panic("takuzu: no complete grid")
		}
	}
	g := newGrid(createEmptyState(size))
	for y := range size {
		for x := range size {
			g[y][x] = zeroCell
			if st.rowOne[y]&(1<<x) != 0 {
				g[y][x] = oneCell
			}
		}
	}
	return g
}

func generatePuzzleSeeded(complete grid, size int, prefilled float64, rng *rand.Rand) (puzzle grid, provided [][]bool) {
	puzzle = complete.clone()
	provided = make([][]bool, size)
	for y := range size {
		provided[y] = make([]bool, size)
		for x := range size {
			provided[y][x] = true
		}
	}

	target := int(prefilled * float64(size*size))

	rowProvided := make([]int, size)
	colProvided := make([]int, size)
	for i := range size {
		rowProvided[i] = size
		colProvided[i] = size
	}

	candidates := make([]cellPos, 0, size*size)
	for y := range size {
		for x := range size {
			candidates = append(candidates, cellPos{x, y})
		}
	}
	rng.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	solver := acquireLineSolver(size)
	defer releaseLineSolver(solver)
	filled := size * size
	for len(candidates) > 0 && filled > target {
		bestIdx := pickRemovalCandidate(candidates, puzzle, rowProvided, colProvided, rng)
		p := candidates[bestIdx]
		last := len(candidates) - 1
		candidates[bestIdx] = candidates[last]
		candidates = candidates[:last]

		if puzzle[p.y][p.x] == emptyCell {
			continue
		}

		saved := puzzle[p.y][p.x]
		if removalBreaksUniqueness(solver, puzzle, p, saved) {
			continue
		}
		puzzle[p.y][p.x] = emptyCell
		provided[p.y][p.x] = false
		filled--
		rowProvided[p.y]--
		colProvided[p.x]--
	}

	return puzzle, provided
}

func removalBreaksUniqueness(solver *lineSolver, puzzle grid, p cellPos, saved rune) bool {
	flipped := zeroCell
	if saved == zeroCell {
		flipped = oneCell
	}
	puzzle[p.y][p.x] = flipped
	found := solver.countGrid(puzzle, 1) > 0
	puzzle[p.y][p.x] = saved
	return found
}

func pickRemovalCandidate(candidates []cellPos, puzzle grid, rowProvided, colProvided []int, rng *rand.Rand) int {
	bestIdx := 0
	bestScore := clueRemovalScore(candidates[0], puzzle, rowProvided, colProvided)

	for i := 1; i < len(candidates); i++ {
		score := clueRemovalScore(candidates[i], puzzle, rowProvided, colProvided)
		if score > bestScore || (score == bestScore && rng.IntN(2) == 0) {
			bestIdx = i
			bestScore = score
		}
	}

	return bestIdx
}

func clueRemovalScore(p cellPos, puzzle grid, rowProvided, colProvided []int) int {
	size := len(puzzle)
	score := rowProvided[p.y] + colProvided[p.x]

	if p.x > 0 && puzzle[p.y][p.x-1] != emptyCell {
		score++
	}
	if p.x < size-1 && puzzle[p.y][p.x+1] != emptyCell {
		score++
	}
	if p.y > 0 && puzzle[p.y-1][p.x] != emptyCell {
		score++
	}
	if p.y < size-1 && puzzle[p.y+1][p.x] != emptyCell {
		score++
	}

	return score
}

func checkConstraints(g grid, size int) bool {
	half := size / 2
	for i := range size {
		zeroRow, oneRow := 0, 0
		zeroCol, oneCol := 0, 0
		for j := range size {
			switch g[i][j] {
			case zeroCell:
				zeroRow++
			case oneCell:
				oneRow++
			}
			switch g[j][i] {
			case zeroCell:
				zeroCol++
			case oneCell:
				oneCol++
			}
			if j >= 2 && g[i][j] == g[i][j-1] && g[i][j] == g[i][j-2] {
				return false
			}
			if j >= 2 && g[j][i] == g[j-1][i] && g[j][i] == g[j-2][i] {
				return false
			}
		}
		if zeroRow != half || oneRow != half {
			return false
		}
		if zeroCol != half || oneCol != half {
			return false
		}
	}
	return true
}

func hasUniqueLines(g grid, size int) bool {
	for i := range size {
		for j := i + 1; j < size; j++ {
			if rowEqual(g[i], g[j]) {
				return false
			}
		}
	}
	for i := range size {
		for j := i + 1; j < size; j++ {
			if colEqual(g, size, i, j) {
				return false
			}
		}
	}
	return true
}

func rowEqual(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func colEqual(g grid, size, c1, c2 int) bool {
	for r := range size {
		if g[r][c1] != g[r][c2] {
			return false
		}
	}
	return true
}

func GenerateCompleteGridSeeded(size int, rng *rand.Rand) [][]rune {
	return generateCompleteSeeded(size, rng).clone()
}
