package hitori

import (
	"context"
	"errors"
	"math/rand/v2"
	"slices"
	"sort"
)

type cellPos struct{ x, y int }

// generateLatinSquare creates an NxN grid where each number 1..N appears
// exactly once in each row and column. Uses cyclic shifts with row and
// column shuffling.
func generateLatinSquare(size int) grid {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return generateLatinSquareSeeded(size, rng)
}

func generateLatinSquareSeeded(size int, rng *rand.Rand) grid {
	firstRow := make([]rune, size)
	for i := range size {
		firstRow[i] = rune('1' + i)
	}
	rng.Shuffle(len(firstRow), func(i, j int) {
		firstRow[i], firstRow[j] = firstRow[j], firstRow[i]
	})

	g := make(grid, size)
	for y := range size {
		g[y] = make([]rune, size)
		for x := range size {
			g[y][x] = firstRow[(x+y)%size]
		}
	}

	cols := make([]int, size)
	for i := range size {
		cols[i] = i
	}
	rng.Shuffle(len(cols), func(i, j int) {
		cols[i], cols[j] = cols[j], cols[i]
	})

	rowOrder := make([]int, size)
	for i := range size {
		rowOrder[i] = i
	}
	rng.Shuffle(len(rowOrder), func(i, j int) {
		rowOrder[i], rowOrder[j] = rowOrder[j], rowOrder[i]
	})

	result := make(grid, size)
	for y := range size {
		result[y] = make([]rune, size)
		for x := range size {
			result[y][x] = g[rowOrder[y]][cols[x]]
		}
	}

	return result
}

// generateValidMask determines which cells should be black. The mask
// satisfies: no adjacent black cells, and all white cells connected.
func generateValidMask(size int, blackRatio float64) [][]bool {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return generateValidMaskSeeded(size, blackRatio, rng)
}

func generateValidMaskSeeded(size int, blackRatio float64, rng *rand.Rand) [][]bool {
	mask := make([][]bool, size)
	for y := range size {
		mask[y] = make([]bool, size)
	}

	targetBlack := int(blackRatio * float64(size*size))

	positions := make([]cellPos, 0, size*size)
	for y := range size {
		for x := range size {
			positions = append(positions, cellPos{x, y})
		}
	}
	rng.Shuffle(len(positions), func(i, j int) {
		positions[i], positions[j] = positions[j], positions[i]
	})

	blackCount := 0
	for _, p := range positions {
		if blackCount >= targetBlack {
			break
		}

		if hasOrthogonalNeighbor(mask, size, p.x, p.y) {
			continue
		}

		mask[p.y][p.x] = true

		if requiresConnectivityCheck(mask, size, p.x, p.y) &&
			!whiteCellsConnected(mask, size) {
			mask[p.y][p.x] = false
			continue
		}

		blackCount++
	}

	return mask
}

func hasOrthogonalNeighbor(mask [][]bool, size, x, y int) bool {
	if x > 0 && mask[y][x-1] {
		return true
	}
	if x < size-1 && mask[y][x+1] {
		return true
	}
	if y > 0 && mask[y-1][x] {
		return true
	}
	if y < size-1 && mask[y+1][x] {
		return true
	}
	return false
}

func requiresConnectivityCheck(mask [][]bool, size, x, y int) bool {
	neighbors := 0
	if x > 0 && !mask[y][x-1] {
		neighbors++
	}
	if x < size-1 && !mask[y][x+1] {
		neighbors++
	}
	if y > 0 && !mask[y-1][x] {
		neighbors++
	}
	if y < size-1 && !mask[y+1][x] {
		neighbors++
	}
	return neighbors > 1
}

func whiteCellsConnected(mask [][]bool, size int) bool {
	startX, startY := -1, -1
	whiteCount := 0
	for y := range size {
		for x := range size {
			if !mask[y][x] {
				whiteCount++
				if startX == -1 {
					startX, startY = x, y
				}
			}
		}
	}
	if whiteCount <= 1 {
		return true
	}

	visited := make([][]bool, size)
	for y := range size {
		visited[y] = make([]bool, size)
	}

	queue := []cellPos{{startX, startY}}
	visited[startY][startX] = true
	visitedCount := 1

	dirs := [4]cellPos{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, d := range dirs {
			nx, ny := curr.x+d.x, curr.y+d.y
			if nx >= 0 && nx < size && ny >= 0 && ny < size &&
				!visited[ny][nx] && !mask[ny][nx] {
				visited[ny][nx] = true
				visitedCount++
				queue = append(queue, cellPos{nx, ny})
			}
		}
	}

	return visitedCount == whiteCount
}

// constructPuzzleSeeded builds the initial puzzle grid from a Latin square and mask.
// White cells keep their original number. Black cells get a duplicate from
// a white cell in the same row.
func constructPuzzleSeeded(baseGrid grid, mask [][]bool, rng *rand.Rand) grid {
	size := len(baseGrid)
	puzzle := baseGrid.clone()

	for y := range size {
		for x := range size {
			if !mask[y][x] {
				continue
			}
			// Collect white cell numbers in same row.
			var rowNums []rune
			for cx := range size {
				if cx != x && !mask[y][cx] {
					rowNums = append(rowNums, baseGrid[y][cx])
				}
			}
			if len(rowNums) > 0 {
				puzzle[y][x] = rowNums[rng.IntN(len(rowNums))]
				continue
			}
			// Fallback: column numbers.
			var colNums []rune
			for cy := range size {
				if cy != y && !mask[cy][x] {
					colNums = append(colNums, baseGrid[cy][x])
				}
			}
			if len(colNums) > 0 {
				puzzle[y][x] = colNums[rng.IntN(len(colNums))]
			}
		}
	}
	return puzzle
}

func refinePuzzleSeededContext(ctx context.Context, puzzle grid, mask [][]bool, size int, rng *rand.Rand) (grid, bool) {
	// Collect black cell positions.
	var blackCells []cellPos
	for y := range size {
		for x := range size {
			if mask[y][x] {
				blackCells = append(blackCells, cellPos{x, y})
			}
		}
	}

	if len(blackCells) == 0 {
		return puzzle, countPuzzleSolutionsContext(ctx, puzzle, size, 2) == 1
	}

	// Try to refine each black cell's value to reduce solution count.
	refined := puzzle.clone()
	currentCount := countPuzzleSolutionsContext(ctx, refined, size, 3)
	for _, bc := range blackCells {
		if ctx.Err() != nil {
			return refined, false
		}
		// Collect candidate numbers for this black cell.
		candidates := cellCandidates(refined, mask, size, bc.x, bc.y)
		rankRefinementCandidates(refined, mask, size, bc.x, bc.y, candidates, rng)

		best := refined[bc.y][bc.x]
		bestCount := currentCount

		for _, num := range candidates {
			if num == best {
				continue
			}
			refined[bc.y][bc.x] = num
			c := countPuzzleSolutionsContext(ctx, refined, size, 3)
			if c == 1 {
				return refined, true
			}
			if c > 0 && c < bestCount {
				best = num
				bestCount = c
			}
		}
		refined[bc.y][bc.x] = best
		currentCount = bestCount

		if currentCount == 1 {
			return refined, true
		}
	}

	return refined, countPuzzleSolutionsContext(ctx, refined, size, 2) == 1
}

func rankRefinementCandidates(
	puzzle grid,
	mask [][]bool,
	size, x, y int,
	candidates []rune,
	rng *rand.Rand,
) {
	if len(candidates) <= 1 {
		return
	}

	rng.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	for i := 1; i < len(candidates); i++ {
		key := candidates[i]
		keyScore := candidateConstraintScore(puzzle, mask, size, x, y, key)
		j := i - 1
		for ; j >= 0; j-- {
			score := candidateConstraintScore(puzzle, mask, size, x, y, candidates[j])
			if score >= keyScore {
				break
			}
			candidates[j+1] = candidates[j]
		}
		candidates[j+1] = key
	}
}

func candidateConstraintScore(puzzle grid, mask [][]bool, size, x, y int, num rune) int {
	score := 0
	for cx := range size {
		if cx != x && !mask[y][cx] && puzzle[y][cx] == num {
			score++
		}
	}
	for cy := range size {
		if cy != y && !mask[cy][x] && puzzle[cy][x] == num {
			score++
		}
	}
	return score
}

// cellCandidates returns all valid number choices for a black cell at (x,y):
// any number that appears among white cells in the same row or column.
func cellCandidates(puzzle grid, mask [][]bool, size, x, y int) []rune {
	seen := map[rune]bool{}
	for cx := range size {
		if cx != x && !mask[y][cx] {
			seen[puzzle[y][cx]] = true
		}
	}
	for cy := range size {
		if cy != y && !mask[cy][x] {
			seen[puzzle[cy][x]] = true
		}
	}
	result := make([]rune, 0, len(seen))
	for num := range seen {
		result = append(result, num)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i] < result[j]
	})
	return result
}

// solverState is used during backtracking to track cell assignments.
type solverState int

const (
	unknown solverState = iota
	white
	black
)

func countPuzzleSolutions(puzzle grid, size, limit int) int {
	return countPuzzleSolutionsContext(context.Background(), puzzle, size, limit)
}

func countPuzzleSolutionsContext(ctx context.Context, puzzle grid, size, limit int) int {
	s := newHitoriSolver(ctx, puzzle, size)
	return s.count(make([]solverState, size*size), limit)
}

// hitoriSolver counts solutions by propagation plus branching. Each
// assignment is pushed through the two local rules (a white cell shades every
// same-number cell in its row and column; a shaded cell whitens its
// neighbors) and every state is pruned as soon as the unshaded cells can no
// longer stay connected.
type hitoriSolver struct {
	ctx    context.Context
	puzzle grid
	size   int
	steps  int
	queue  []int
	vals   []solverState
	seen   []bool
	stack  []int
	shaded bool // set by assign when it shades a cell
}

func newHitoriSolver(ctx context.Context, puzzle grid, size int) *hitoriSolver {
	return &hitoriSolver{
		ctx:    ctx,
		puzzle: puzzle,
		size:   size,
		queue:  make([]int, 0, size*size),
		vals:   make([]solverState, 0, size*size),
		seen:   make([]bool, size*size),
		stack:  make([]int, 0, size*size),
	}
}

// assign sets cell c and propagates; it reports false on contradiction.
func (s *hitoriSolver) assign(st []solverState, c int, v solverState) bool {
	n := s.size
	s.shaded = false
	queue, vals := append(s.queue[:0], c), append(s.vals[:0], v)
	for head := 0; head < len(queue); head++ {
		c, v := queue[head], vals[head]
		if st[c] == v {
			continue
		}
		if st[c] != unknown {
			s.queue, s.vals = queue, vals
			return false
		}
		st[c] = v
		s.shaded = s.shaded || v == black
		x, y := c%n, c/n
		if v == white {
			num := s.puzzle[y][x]
			for i := range n {
				if i != x && s.puzzle[y][i] == num {
					queue, vals = append(queue, y*n+i), append(vals, black)
				}
				if i != y && s.puzzle[i][x] == num {
					queue, vals = append(queue, i*n+x), append(vals, black)
				}
			}
			continue
		}
		if x > 0 {
			queue, vals = append(queue, c-1), append(vals, white)
		}
		if x < n-1 {
			queue, vals = append(queue, c+1), append(vals, white)
		}
		if y > 0 {
			queue, vals = append(queue, c-n), append(vals, white)
		}
		if y < n-1 {
			queue, vals = append(queue, c+n), append(vals, white)
		}
	}
	s.queue, s.vals = queue, vals
	return true
}

// connected reports whether all unshaded (white or unknown) cells form one
// orthogonally connected region.
func (s *hitoriSolver) connected(st []solverState) bool {
	n := s.size
	start := -1
	open := 0
	for c, v := range st {
		if v != black {
			open++
			if start < 0 {
				start = c
			}
		}
	}
	if start < 0 {
		return false
	}
	seen := s.seen
	clear(seen)
	stack := append(s.stack[:0], start)
	seen[start] = true
	reached := 0
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		reached++
		x, y := c%n, c/n
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= n || ny >= n {
				continue
			}
			nc := ny*n + nx
			if !seen[nc] && st[nc] != black {
				seen[nc] = true
				stack = append(stack, nc)
			}
		}
	}
	return reached == open
}

// branchCell picks the unknown cell whose number repeats most often in its
// row and column, or -1 when every cell is decided.
func (s *hitoriSolver) branchCell(st []solverState) int {
	n := s.size
	best, bestScore := -1, -1
	for c, v := range st {
		if v != unknown {
			continue
		}
		x, y := c%n, c/n
		num := s.puzzle[y][x]
		score := 0
		for i := range n {
			if i != x && s.puzzle[y][i] == num && st[y*n+i] != black {
				score++
			}
			if i != y && s.puzzle[i][x] == num && st[i*n+x] != black {
				score++
			}
		}
		if score > bestScore {
			best, bestScore = c, score
		}
	}
	return best
}

func (s *hitoriSolver) count(st []solverState, limit int) int {
	if limit <= 0 {
		return 0
	}
	s.steps++
	if s.steps&1023 == 0 && s.ctx.Err() != nil {
		return -1
	}
	c := s.branchCell(st)
	if c < 0 {
		return 1
	}
	total := 0
	for _, v := range [2]solverState{black, white} {
		next := slices.Clone(st)
		if !s.assign(next, c, v) || (s.shaded && !s.connected(next)) {
			continue
		}
		got := s.count(next, limit-total)
		if got < 0 {
			return got
		}
		total += got
		if total >= limit {
			return total
		}
	}
	return total
}

// Generate creates a Hitori puzzle of the given size. Returns the puzzle
// numbers grid or an error if generation fails after all attempts.
func Generate(size int, blackRatio float64) (grid, error) {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return GenerateSeeded(size, blackRatio, rng)
}

func GenerateSeeded(size int, blackRatio float64, rng *rand.Rand) (grid, error) {
	return GenerateSeededContext(context.Background(), size, blackRatio, rng)
}

func GenerateSeededContext(ctx context.Context, size int, blackRatio float64, rng *rand.Rand) (grid, error) {
	const maxAttempts = 200

	for range maxAttempts {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		baseGrid := generateLatinSquareSeeded(size, rng)
		mask := generateValidMaskSeeded(size, blackRatio, rng)
		puzzle := constructPuzzleSeeded(baseGrid, mask, rng)

		// First try the random construction.
		if countPuzzleSolutionsContext(ctx, puzzle, size, 2) == 1 {
			return puzzle, nil
		}

		// Refine by trying different values for black cells.
		refined, ok := refinePuzzleSeededContext(ctx, puzzle, mask, size, rng)
		if ok {
			return refined, nil
		}
	}

	return nil, errors.New("failed to generate hitori puzzle after max attempts")
}
