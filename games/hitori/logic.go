package hitori

import "slices"

type technique int

const (
	techNeighbor technique = iota
	techDuplicate
	techLone
	techSandwich
	techPair
	techConnectivity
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

type logicGrade struct {
	Solved  bool
	Hardest technique
	Uses    [techCount]int
}

type logicSolver struct {
	puzzle  grid
	n       int
	lines   [][]int
	peers   [][]int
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

type cutFinder struct {
	disc, low []int
	cut       []bool
}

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
