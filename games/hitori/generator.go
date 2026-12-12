package hitori

import (
	"context"
	"errors"
	"math/rand/v2"
	"sort"
)

type cellPos struct{ x, y int }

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

func constructPuzzleSeeded(baseGrid grid, mask [][]bool, rng *rand.Rand) grid {
	size := len(baseGrid)
	puzzle := baseGrid.clone()

	for y := range size {
		for x := range size {
			if !mask[y][x] {
				continue
			}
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

	refined := puzzle.clone()
	currentCount := countPuzzleSolutionsContext(ctx, refined, size, 3)
	for _, bc := range blackCells {
		if ctx.Err() != nil {
			return refined, false
		}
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

type solverState int

const (
	unknown solverState = iota
	white
	black
)

func countPuzzleSolutionsContext(ctx context.Context, puzzle grid, size, limit int) int {
	s := newHitoriSolver(ctx, puzzle, size)
	return s.count(make([]solverState, size*size), limit)
}

type hitoriSolver struct {
	ctx    context.Context
	puzzle grid
	size   int
	steps  int
	queue  []int
	vals   []solverState
	stack  []int
	shaded bool
	cuts   cutFinder

	// newBlack lists the cells the last assign shaded; mark and gen stamp
	// cells for connectedAfter.
	newBlack []int
	mark     []int
	gen      int

	levels [][]solverState
	depth  int

	// dups[c] lists the other cells in c's row and column holding c's number.
	dups [][]int
}

func newHitoriSolver(ctx context.Context, puzzle grid, size int) *hitoriSolver {
	return &hitoriSolver{
		ctx:    ctx,
		puzzle: puzzle,
		size:   size,
		queue:  make([]int, 0, size*size),
		vals:   make([]solverState, 0, size*size),
		stack:  make([]int, 0, size*size),
		mark:   make([]int, size*size),
		dups:   sameNumberCells(puzzle, size),
	}
}

func sameNumberCells(puzzle grid, n int) [][]int {
	dups := make([][]int, n*n)
	for c := range dups {
		x, y := c%n, c/n
		num := puzzle[y][x]
		for i := range n {
			if i != x && puzzle[y][i] == num {
				dups[c] = append(dups[c], y*n+i)
			}
			if i != y && puzzle[i][x] == num {
				dups[c] = append(dups[c], i*n+x)
			}
		}
	}
	return dups
}

func (s *hitoriSolver) assign(st []solverState, c int, v solverState) bool {
	n := s.size
	s.shaded = false
	s.newBlack = s.newBlack[:0]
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
		if v == black {
			s.shaded = true
			s.newBlack = append(s.newBlack, c)
		}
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

// connectedAfter reports whether the unshaded cells are still connected
// after the last assign, given that they were before it. Only the cells it
// shaded can split them, so it is enough that their unshaded neighbors all
// meet, and the search stops as soon as they do.
func (s *hitoriSolver) connectedAfter(st []solverState) bool {
	n := s.size
	s.gen++
	target := s.gen
	targets := 0
	start := -1
	for _, b := range s.newBlack {
		x := b % n
		for _, nc := range [4]int{b - 1, b + 1, b - n, b + n} {
			switch {
			case nc == b-1 && x == 0, nc == b+1 && x == n-1, nc < 0, nc >= n*n:
				continue
			}
			if st[nc] != black && s.mark[nc] != target {
				s.mark[nc] = target
				targets++
				start = nc
			}
		}
	}
	if targets <= 1 {
		return targets == 1 || s.anyOpen(st)
	}
	s.gen++
	visit := s.gen
	stack := append(s.stack[:0], start)
	s.mark[start] = visit
	targets--
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x := c % n
		for _, nc := range [4]int{c - 1, c + 1, c - n, c + n} {
			switch {
			case nc == c-1 && x == 0, nc == c+1 && x == n-1, nc < 0, nc >= n*n:
				continue
			}
			if st[nc] == black || s.mark[nc] == visit {
				continue
			}
			if s.mark[nc] == target {
				targets--
				if targets == 0 {
					s.stack = stack
					return true
				}
			}
			s.mark[nc] = visit
			stack = append(stack, nc)
		}
	}
	s.stack = stack
	return false
}

func (s *hitoriSolver) anyOpen(st []solverState) bool {
	for _, v := range st {
		if v != black {
			return true
		}
	}
	return false
}

func (s *hitoriSolver) branchCell(st []solverState) (int, int) {
	best, bestScore := -1, -1
	for c, v := range st {
		if v != unknown {
			continue
		}
		score := 0
		for _, d := range s.dups[c] {
			if st[d] != black {
				score++
			}
		}
		if score > bestScore {
			best, bestScore = c, score
		}
	}
	return best, bestScore
}

func (s *hitoriSolver) countFree(st []solverState, limit int) int {
	markCutCells(st, s.size, &s.cuts)
	total := 1
	for c, v := range st {
		if total >= limit {
			break
		}
		if v == unknown && !s.cuts.cut[c] && !s.touchesBlack(st, c) {
			total++
		}
	}
	return total
}

func (s *hitoriSolver) touchesBlack(st []solverState, c int) bool {
	n := s.size
	x, y := c%n, c/n
	return x > 0 && st[c-1] == black ||
		x < n-1 && st[c+1] == black ||
		y > 0 && st[c-n] == black ||
		y < n-1 && st[c+n] == black
}

func (s *hitoriSolver) count(st []solverState, limit int) int {
	if limit <= 0 {
		return 0
	}
	s.steps++
	if s.steps&1023 == 0 && s.ctx.Err() != nil {
		return -1
	}
	c, score := s.branchCell(st)
	if c < 0 {
		return 1
	}
	if score == 0 {
		return s.countFree(st, limit)
	}
	// Each depth reuses one buffer for its children.
	if len(s.levels) <= s.depth {
		s.levels = append(s.levels, make([]solverState, len(st)))
	}
	next := s.levels[s.depth]
	total := 0
	for _, v := range [2]solverState{black, white} {
		copy(next, st)
		if !s.assign(next, c, v) || (s.shaded && !s.connectedAfter(next)) {
			continue
		}
		s.depth++
		got := s.count(next, limit-total)
		s.depth--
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

func GenerateSeededContext(ctx context.Context, size int, blackRatio float64, rng *rand.Rand) (grid, error) {
	const maxAttempts = 200

	for range maxAttempts {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		baseGrid := generateLatinSquareSeeded(size, rng)
		mask := generateValidMaskSeeded(size, blackRatio, rng)
		puzzle := constructPuzzleSeeded(baseGrid, mask, rng)

		if countPuzzleSolutionsContext(ctx, puzzle, size, 2) == 1 {
			return puzzle, nil
		}

		refined, ok := refinePuzzleSeededContext(ctx, puzzle, mask, size, rng)
		if ok {
			return refined, nil
		}
	}

	return nil, errors.New("failed to generate hitori puzzle after max attempts")
}
