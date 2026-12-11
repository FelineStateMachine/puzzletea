package hitori

import "slices"

// technique is a human Hitori deduction, ordered from easiest to hardest.
type technique int

const (
	// techNeighbor keeps every neighbor of a shaded cell unshaded.
	techNeighbor technique = iota
	// techDuplicate shades every cell that repeats an unshaded cell's
	// number in its row or column.
	techDuplicate
	// techLone keeps a cell unshaded once no other open cell in its row or
	// column shares its number. In a puzzle with one solution, shading such
	// a cell is never needed, so it stays unshaded.
	techLone
	// techSandwich keeps the cell between two equal numbers unshaded: one
	// of the pair must be shaded, and it touches the middle cell.
	techSandwich
	// techPair shades every other copy of a number that appears in two
	// adjacent cells of a line: one of the adjacent pair stays unshaded.
	techPair
	// techConnectivity keeps a cell unshaded when shading it would cut the
	// unshaded cells in two.
	techConnectivity
	// techContradiction fills a cell whose other value leads, through the
	// techniques above, to a broken rule.
	techContradiction
	techCount
)

var techniqueNames = [techCount]string{
	techNeighbor:      "neighbor",
	techDuplicate:     "duplicate",
	techLone:          "lone",
	techSandwich:      "sandwich",
	techPair:          "pair",
	techConnectivity:  "connectivity",
	techContradiction: "contradiction",
}

// logicGrade records how a technique solver, which always applies the
// easiest technique that makes progress, gets through a puzzle.
type logicGrade struct {
	Solved  bool
	Hardest technique // -1 when no technique was needed
	Uses    [techCount]int
}

// logicSolver solves a puzzle with human techniques only, never guessing.
type logicSolver struct {
	puzzle grid
	n      int
	// lines lists every row and column as cell indexes.
	lines [][]int
	// peers lists, for each cell, the other cells in its row and column
	// with the same number.
	peers [][]int
	// scratch for connectivity checks
	seen    []bool
	pending []int
	cuts    cutFinder
}

func newLogicSolver(puzzle grid) *logicSolver {
	n := len(puzzle)
	s := &logicSolver{
		puzzle: puzzle,
		n:      n,
		peers:  make([][]int, n*n),
		seen:   make([]bool, n*n),
	}
	for i := range n {
		row := make([]int, n)
		col := make([]int, n)
		for j := range n {
			row[j] = i*n + j
			col[j] = j*n + i
		}
		s.lines = append(s.lines, row, col)
	}
	for c := range n * n {
		x, y := c%n, c/n
		for i := range n {
			if i != x && puzzle[y][i] == puzzle[y][x] {
				s.peers[c] = append(s.peers[c], y*n+i)
			}
			if i != y && puzzle[i][x] == puzzle[y][x] {
				s.peers[c] = append(s.peers[c], i*n+x)
			}
		}
	}
	return s
}

func (s *logicSolver) num(c int) rune {
	return s.puzzle[c/s.n][c%s.n]
}

// gradeLogic solves the puzzle with human techniques and records which ones
// it needed. Each use counts the cells one technique filled in one pass.
func (s *logicSolver) gradeLogic() logicGrade {
	grade := logicGrade{Hardest: -1}
	st := make([]solverState, s.n*s.n)
	for !s.solved(st) {
		progressed := false
		for t := range techCount {
			filled, ok := s.applyTechnique(st, t)
			if !ok {
				return grade
			}
			if filled > 0 {
				grade.Uses[t] += filled
				grade.Hardest = max(grade.Hardest, t)
				progressed = true
				break
			}
		}
		if !progressed {
			return grade
		}
	}
	grade.Solved = true
	return grade
}

func (s *logicSolver) solved(st []solverState) bool {
	for _, v := range st {
		if v == unknown {
			return false
		}
	}
	return true
}

// set fills cell c and reports false when that breaks a rule: two
// adjacent shaded cells or two equal unshaded numbers in a line.
func (s *logicSolver) set(st []solverState, c int, v solverState) bool {
	if st[c] != unknown {
		return st[c] == v
	}
	st[c] = v
	if v == white {
		for _, p := range s.peers[c] {
			if st[p] == white {
				return false
			}
		}
		return true
	}
	ok := true
	s.forNeighbors(c, func(nc int) {
		if st[nc] == black {
			ok = false
		}
	})
	return ok
}

func (s *logicSolver) forNeighbors(c int, fn func(int)) {
	n := s.n
	x, y := c%n, c/n
	if x > 0 {
		fn(c - 1)
	}
	if x < n-1 {
		fn(c + 1)
	}
	if y > 0 {
		fn(c - n)
	}
	if y < n-1 {
		fn(c + n)
	}
}

// applyTechnique fills every cell t deduces from the current state and
// returns how many it filled, or false when the state breaks a rule. A
// contradiction fills one cell at a time, since each is a separate chain of
// reasoning.
func (s *logicSolver) applyTechnique(st []solverState, t technique) (int, bool) {
	if t == techContradiction {
		return s.applyContradiction(st)
	}
	toWhite, toBlack := s.deduce(st, t)
	filled := 0
	for _, c := range toWhite {
		if st[c] == unknown {
			filled++
		}
		if !s.set(st, c, white) {
			return filled, false
		}
	}
	for _, c := range toBlack {
		if st[c] == unknown {
			filled++
		}
		if !s.set(st, c, black) {
			return filled, false
		}
	}
	if t == techDuplicate && filled > 0 && !s.connected(st) {
		return filled, false
	}
	return filled, true
}

// deduce returns the unknown cells t forces unshaded and shaded.
func (s *logicSolver) deduce(st []solverState, t technique) (toWhite, toBlack []int) {
	switch t {
	case techNeighbor:
		for c, v := range st {
			if v == black {
				s.forNeighbors(c, func(nc int) {
					if st[nc] == unknown {
						toWhite = append(toWhite, nc)
					}
				})
			}
		}
	case techDuplicate:
		for c, v := range st {
			if v != white {
				continue
			}
			for _, p := range s.peers[c] {
				if st[p] == unknown {
					toBlack = append(toBlack, p)
				}
			}
		}
	case techLone:
		for c, v := range st {
			if v != unknown {
				continue
			}
			lone := true
			for _, p := range s.peers[c] {
				if st[p] != black {
					lone = false
					break
				}
			}
			if lone {
				toWhite = append(toWhite, c)
			}
		}
	case techSandwich:
		for _, line := range s.lines {
			for i := 1; i+1 < len(line); i++ {
				if st[line[i]] == unknown && s.num(line[i-1]) == s.num(line[i+1]) {
					toWhite = append(toWhite, line[i])
				}
			}
		}
	case techPair:
		for _, line := range s.lines {
			for i := 0; i+1 < len(line); i++ {
				a := s.num(line[i])
				if a != s.num(line[i+1]) {
					continue
				}
				for j, c := range line {
					if j != i && j != i+1 && st[c] == unknown && s.num(c) == a {
						toBlack = append(toBlack, c)
					}
				}
			}
		}
	case techConnectivity:
		toWhite = s.cutCells(st)
	}
	return toWhite, toBlack
}

// applyContradiction tries each value of each unknown cell, follows it
// with the easier techniques, and fills the first cell whose trial breaks a
// rule with its other value.
func (s *logicSolver) applyContradiction(st []solverState) (int, bool) {
	trial := make([]solverState, len(st))
	for c, v := range st {
		if v != unknown {
			continue
		}
		for _, guess := range [2]solverState{black, white} {
			copy(trial, st)
			if s.set(trial, c, guess) && s.propagate(trial) {
				continue
			}
			other := white
			if guess == white {
				other = black
			}
			return 1, s.set(st, c, other)
		}
	}
	return 0, true
}

// propagate applies the techniques below contradiction until none makes
// progress, and reports false once the state breaks a rule.
func (s *logicSolver) propagate(st []solverState) bool {
	if !s.connected(st) {
		return false
	}
	for {
		progressed := false
		for t := range techContradiction {
			filled, ok := s.applyTechnique(st, t)
			if !ok {
				return false
			}
			if filled > 0 {
				progressed = true
				break
			}
		}
		if !progressed {
			return true
		}
	}
}

// connected reports whether the open (not shaded) cells form one region.
func (s *logicSolver) connected(st []solverState) bool {
	start, open := -1, 0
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
	clear(s.seen)
	stack := append(s.pending[:0], start)
	s.seen[start] = true
	reached := 0
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		reached++
		s.forNeighbors(c, func(nc int) {
			if !s.seen[nc] && st[nc] != black {
				s.seen[nc] = true
				stack = append(stack, nc)
			}
		})
	}
	s.pending = stack
	return reached == open
}

// cutCells returns the unknown cells whose shading would split the open
// cells.
func (s *logicSolver) cutCells(st []solverState) []int {
	markCutCells(st, s.n, &s.cuts)
	var cells []int
	for c, cut := range s.cuts.cut {
		if cut && st[c] == unknown {
			cells = append(cells, c)
		}
	}
	return cells
}

// cutFinder holds the buffers markCutCells reuses between calls.
type cutFinder struct {
	disc, low []int
	cut       []bool
}

// markCutCells sets f.cut for the open (not shaded) cells whose shading
// would split the open cells into separate regions: the articulation points
// of the open-cell graph, found with Tarjan's depth-first search.
func markCutCells(st []solverState, n int, f *cutFinder) {
	if len(f.cut) != len(st) {
		f.disc = make([]int, len(st))
		f.low = make([]int, len(st))
		f.cut = make([]bool, len(st))
	}
	clear(f.disc)
	clear(f.cut)
	start := slices.IndexFunc(st, func(v solverState) bool { return v != black })
	if start < 0 {
		return
	}
	timer := 0
	var visit func(c, parent int)
	visit = func(c, parent int) {
		timer++
		f.disc[c], f.low[c] = timer, timer
		children := 0
		x, y := c%n, c/n
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= n || ny >= n {
				continue
			}
			nc := ny*n + nx
			if st[nc] == black || nc == parent {
				continue
			}
			if f.disc[nc] != 0 {
				f.low[c] = min(f.low[c], f.disc[nc])
				continue
			}
			children++
			visit(nc, c)
			f.low[c] = min(f.low[c], f.low[nc])
			if parent >= 0 && f.low[nc] >= f.disc[c] {
				f.cut[c] = true
			}
		}
		if parent < 0 && children > 1 {
			f.cut[c] = true
		}
	}
	visit(start, -1)
}
