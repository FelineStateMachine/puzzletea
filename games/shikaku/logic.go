package shikaku

import "slices"

type technique int

const (
	techSingle technique = iota
	techOverlap
	techHidden
	techBlock
	techContradiction
	techCount
)

var techniqueNames = [techCount]string{
	techSingle:        "single",
	techOverlap:       "overlap",
	techHidden:        "hidden",
	techBlock:         "block",
	techContradiction: "contradiction",
}

type logicGrade struct {
	Solved  bool
	Hardest technique
	Uses    [techCount]int
}

type logicState struct {
	owner []int
	cands [][]Rectangle
}

type logicSolver struct {
	width, height int
	cover         []int
	coverBy       []int
	cellClues     [][]int
}

func newLogicSolver(p Puzzle) (*logicSolver, logicState, bool) {
	cells := p.Width * p.Height
	s := &logicSolver{
		width:     p.Width,
		height:    p.Height,
		cover:     make([]int, cells),
		coverBy:   make([]int, cells),
		cellClues: make([][]int, cells),
	}
	st := logicState{owner: make([]int, cells), cands: make([][]Rectangle, len(p.Clues))}
	for c := range st.owner {
		st.owner[c] = -1
	}
	area := 0
	for _, clue := range p.Clues {
		area += clue.Value
	}
	if area != cells {
		return s, st, false
	}
	sums := clueSums(p)
	for i, clue := range p.Clues {
		st.cands[i] = clueCandidates(p, sums, clue)
		if len(st.cands[i]) == 0 {
			return s, st, false
		}
		for _, r := range st.cands[i] {
			for y := r.Y; y < r.Y+r.H; y++ {
				for x := r.X; x < r.X+r.W; x++ {
					c := y*p.Width + x
					if n := len(s.cellClues[c]); n == 0 || s.cellClues[c][n-1] != i {
						s.cellClues[c] = append(s.cellClues[c], i)
					}
				}
			}
		}
	}
	for i, clue := range p.Clues {
		if !s.own(st, clue.Y*p.Width+clue.X, i) {
			return s, st, false
		}
	}
	return s, st, true
}

func clueSums(p Puzzle) []int {
	stride := p.Width + 1
	sums := make([]int, stride*(p.Height+1))
	for _, clue := range p.Clues {
		if clue.X >= 0 && clue.Y >= 0 && clue.X < p.Width && clue.Y < p.Height {
			sums[(clue.Y+1)*stride+clue.X+1]++
		}
	}
	for y := 1; y <= p.Height; y++ {
		for x := 1; x <= p.Width; x++ {
			sums[y*stride+x] += sums[(y-1)*stride+x] + sums[y*stride+x-1] - sums[(y-1)*stride+x-1]
		}
	}
	return sums
}

func clueCandidates(p Puzzle, sums []int, clue Clue) []Rectangle {
	stride := p.Width + 1
	var out []Rectangle
	for h := 1; h <= clue.Value; h++ {
		w := clue.Value / h
		if w*h != clue.Value || w > p.Width || h > p.Height {
			continue
		}
		for y := max(0, clue.Y-h+1); y <= min(clue.Y, p.Height-h); y++ {
			for x := max(0, clue.X-w+1); x <= min(clue.X, p.Width-w); x++ {
				n := sums[(y+h)*stride+x+w] - sums[y*stride+x+w] - sums[(y+h)*stride+x] + sums[y*stride+x]
				if n == 1 {
					out = append(out, Rectangle{ClueID: clue.ID, X: x, Y: y, W: w, H: h})
				}
			}
		}
	}
	return out
}

func gradeShikakuLogic(p Puzzle) logicGrade {
	grade := logicGrade{Hardest: -1}
	s, st, ok := newLogicSolver(p)
	if !ok {
		return grade
	}
	for !st.solved() {
		progressed := false
		for t := range techCount {
			n, ok := s.apply(st, t)
			if !ok {
				return grade
			}
			if n > 0 {
				grade.Uses[t] += n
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

func (st logicState) solved() bool {
	for _, o := range st.owner {
		if o < 0 {
			return false
		}
	}
	return true
}

func (st logicState) clone() logicState {
	out := logicState{owner: append([]int(nil), st.owner...), cands: make([][]Rectangle, len(st.cands))}
	for i, c := range st.cands {
		out.cands[i] = append([]Rectangle(nil), c...)
	}
	return out
}

func (s *logicSolver) contains(r Rectangle, c int) bool {
	return r.Contains(c%s.width, c/s.width)
}

func (s *logicSolver) own(st logicState, c, clue int) bool {
	if st.owner[c] >= 0 {
		return st.owner[c] == clue
	}
	st.owner[c] = clue
	if !slices.Contains(s.cellClues[c], clue) {
		return false
	}
	for _, k := range s.cellClues[c] {
		kept := st.cands[k][:0]
		for _, r := range st.cands[k] {
			if s.contains(r, c) == (k == clue) {
				kept = append(kept, r)
			}
		}
		if k != clue && len(kept) == len(st.cands[k]) {
			continue
		}
		st.cands[k] = kept
		if len(kept) == 0 {
			return false
		}
	}
	return true
}

func (s *logicSolver) ownRect(st logicState, r Rectangle, clue int) (int, bool) {
	filled := 0
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			c := y*s.width + x
			if st.owner[c] < 0 {
				filled++
			}
			if !s.own(st, c, clue) {
				return filled, false
			}
		}
	}
	return filled, true
}

func (s *logicSolver) apply(st logicState, t technique) (int, bool) {
	switch t {
	case techSingle:
		filled := 0
		for k, cands := range st.cands {
			if len(cands) == 1 {
				n, ok := s.ownRect(st, cands[0], k)
				if n > 0 {
					filled++
				}
				if !ok {
					return filled, false
				}
			}
		}
		return filled, true
	case techOverlap:
		return s.applyOverlap(st)
	case techHidden:
		return s.applyHidden(st)
	case techBlock:
		return s.applyTrials(st, techOverlap, false)
	default:
		return s.applyTrials(st, techContradiction, true)
	}
}

func (s *logicSolver) applyOverlap(st logicState) (int, bool) {
	filled := 0
	for k := range st.cands {
		cands := st.cands[k]
		if len(cands) < 2 {
			continue
		}
		x0, y0, x1, y1 := cands[0].X, cands[0].Y, cands[0].X+cands[0].W, cands[0].Y+cands[0].H
		for _, r := range cands[1:] {
			x0, y0 = max(x0, r.X), max(y0, r.Y)
			x1, y1 = min(x1, r.X+r.W), min(y1, r.Y+r.H)
		}
		gained := false
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				c := y*s.width + x
				if st.owner[c] >= 0 {
					continue
				}
				gained = true
				if !s.own(st, c, k) {
					return filled + 1, false
				}
			}
		}
		if gained {
			filled++
		}
	}
	return filled, true
}

func (s *logicSolver) countCover(st logicState) bool {
	clear(s.cover)
	for k, cands := range st.cands {
		for _, r := range cands {
			for y := r.Y; y < r.Y+r.H; y++ {
				for x := r.X; x < r.X+r.W; x++ {
					c := y*s.width + x
					if st.owner[c] >= 0 {
						continue
					}
					if s.cover[c] == 0 || s.coverBy[c] != k {
						s.cover[c]++
					}
					s.coverBy[c] = k
				}
			}
		}
	}
	for c, o := range st.owner {
		if o < 0 && s.cover[c] == 0 {
			return false
		}
	}
	return true
}

func (s *logicSolver) applyHidden(st logicState) (int, bool) {
	if !s.countCover(st) {
		return 0, false
	}
	type fact struct{ cell, clue int }
	var facts []fact
	for c, o := range st.owner {
		if o < 0 && s.cover[c] == 1 {
			facts = append(facts, fact{c, s.coverBy[c]})
		}
	}
	filled := 0
	for _, f := range facts {
		if st.owner[f.cell] < 0 {
			filled++
		}
		if !s.own(st, f.cell, f.clue) {
			return filled, false
		}
	}
	return filled, true
}

func (s *logicSolver) applyTrials(st logicState, below technique, firstOnly bool) (int, bool) {
	eliminated := 0
	for k := range st.cands {
		for i := 0; i < len(st.cands[k]); i++ {
			if len(st.cands[k]) < 2 {
				break
			}
			trial := st.clone()
			_, ok := s.ownRect(trial, st.cands[k][i], k)
			if ok {
				ok = s.propagate(trial, below)
			}
			if ok {
				continue
			}
			st.cands[k] = append(st.cands[k][:i], st.cands[k][i+1:]...)
			i--
			eliminated++
			if firstOnly {
				return eliminated, true
			}
		}
	}
	return eliminated, true
}

func (s *logicSolver) propagate(st logicState, below technique) bool {
	if !s.countCover(st) {
		return false
	}
	for {
		progressed := false
		for t := range below {
			n, ok := s.apply(st, t)
			if !ok {
				return false
			}
			if n > 0 {
				progressed = true
				break
			}
		}
		if !progressed {
			return true
		}
	}
}

func countShikakuSolutions(p Puzzle, limit int) int {
	if limit <= 0 || p.Width <= 0 || p.Height <= 0 {
		return 0
	}
	s, st, ok := newLogicSolver(p)
	if !ok {
		return 0
	}
	return s.countSolutions(st, limit)
}

func (s *logicSolver) countSolutions(st logicState, limit int) int {
	if !s.propagate(st, techBlock) {
		return 0
	}
	if st.solved() {
		return 1
	}
	branch := -1
	for k, cands := range st.cands {
		if len(cands) > 1 && (branch < 0 || len(cands) < len(st.cands[branch])) {
			branch = k
		}
	}
	if branch < 0 {
		return 0
	}
	total := 0
	for _, r := range st.cands[branch] {
		trial := st.clone()
		if _, ok := s.ownRect(trial, r, branch); ok {
			total += s.countSolutions(trial, limit-total)
		}
		if total >= limit {
			break
		}
	}
	return total
}
