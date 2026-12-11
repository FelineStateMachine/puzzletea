package rippleeffect

import (
	"context"
	"math/bits"
	"math/rand/v2"
)

type technique int

const (
	techNakedSingle technique = iota
	techHiddenSingle
	techCageSubset
	techRippleReach
	techContradiction
	techCount
)

var techniqueNames = [techCount]string{
	techNakedSingle:   "naked_single",
	techHiddenSingle:  "hidden_single",
	techCageSubset:    "cage_subset",
	techRippleReach:   "ripple_reach",
	techContradiction: "contradiction",
}

type logicGrade struct {
	Solved  bool
	Hardest technique
	Uses    [techCount]int
}

type logicState struct {
	vals []int
	cand []uint16
}

type logicSolver struct {
	w, h  int
	cage  []int
	cells [][]int
	size  []int
}

func newLogicSolver(geo *geometry) *logicSolver {
	s := &logicSolver{
		w:     geo.width,
		h:     geo.height,
		cage:  make([]int, geo.width*geo.height),
		cells: make([][]int, len(geo.cageCells)),
		size:  geo.cageSizes,
	}
	for i, cells := range geo.cageCells {
		for _, p := range cells {
			c := p.y*s.w + p.x
			s.cage[c] = i
			s.cells[i] = append(s.cells[i], c)
		}
	}
	return s
}

func gradeLogic(geo *geometry, givens grid) logicGrade {
	s := newLogicSolver(geo)
	grade := logicGrade{Hardest: -1}
	st, ok := s.initial(givens)
	if !ok {
		return grade
	}
	for !s.solved(st) {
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

func solvedByPropagation(geo *geometry, givens grid) bool {
	s := newLogicSolver(geo)
	st, ok := s.initial(givens)
	return ok && s.propagate(st) && s.solved(st)
}

func (s *logicSolver) initial(givens grid) (logicState, bool) {
	n := s.w * s.h
	st := logicState{vals: make([]int, n), cand: make([]uint16, n)}
	for c := range n {
		st.cand[c] = uint16(1<<(s.size[s.cage[c]]+1)) - 2
	}
	for c := range n {
		if v := givens[c/s.w][c%s.w]; v != 0 && !s.place(st, c, v) {
			return st, false
		}
	}
	return st, true
}

func (s *logicSolver) clone(st logicState) logicState {
	return logicState{vals: append([]int(nil), st.vals...), cand: append([]uint16(nil), st.cand...)}
}

func (s *logicSolver) solved(st logicState) bool {
	for _, v := range st.vals {
		if v == 0 {
			return false
		}
	}
	return true
}

func (s *logicSolver) place(st logicState, c, v int) bool {
	bit := uint16(1) << v
	if st.cand[c]&bit == 0 {
		return false
	}
	st.vals[c] = v
	st.cand[c] = bit
	ok := true
	for _, o := range s.cells[s.cage[c]] {
		if o != c && !s.remove(st, o, bit) {
			ok = false
		}
	}
	x, y := c%s.w, c/s.w
	for step := 1; step < v; step++ {
		for _, p := range [4][2]int{{x - step, y}, {x + step, y}, {x, y - step}, {x, y + step}} {
			if p[0] >= 0 && p[0] < s.w && p[1] >= 0 && p[1] < s.h && !s.remove(st, p[1]*s.w+p[0], bit) {
				ok = false
			}
		}
	}
	return ok
}

func (s *logicSolver) remove(st logicState, c int, bit uint16) bool {
	if st.vals[c] != 0 {
		return st.cand[c] != bit
	}
	st.cand[c] &^= bit
	return st.cand[c] != 0
}

func (s *logicSolver) sees(a, b, v int) bool {
	ax, ay, bx, by := a%s.w, a/s.w, b%s.w, b/s.w
	switch {
	case ay == by:
		d := ax - bx
		return d != 0 && d > -v && d < v
	case ax == bx:
		d := ay - by
		return d != 0 && d > -v && d < v
	}
	return false
}

func (s *logicSolver) apply(st logicState, t technique) (int, bool) {
	switch t {
	case techNakedSingle:
		return s.nakedSingles(st)
	case techHiddenSingle:
		return s.hiddenSingles(st)
	case techCageSubset:
		return s.cageSubsets(st)
	case techRippleReach:
		return s.rippleReach(st)
	default:
		return s.contradiction(st)
	}
}

func (s *logicSolver) nakedSingles(st logicState) (int, bool) {
	placed := 0
	for c, v := range st.vals {
		if v != 0 || bits.OnesCount16(st.cand[c]) != 1 {
			continue
		}
		if !s.place(st, c, bits.TrailingZeros16(st.cand[c])) {
			return placed, false
		}
		placed++
	}
	return placed, true
}

func (s *logicSolver) hiddenSingles(st logicState) (int, bool) {
	placed := 0
	for i, cells := range s.cells {
		for v := 1; v <= s.size[i]; v++ {
			spot, spots := -1, 0
			for _, c := range cells {
				if st.vals[c] == v {
					spots = -1
					break
				}
				if st.vals[c] == 0 && st.cand[c]&(1<<v) != 0 {
					spot = c
					spots++
				}
			}
			if spots == 0 {
				return placed, false
			}
			if spots == 1 {
				if !s.place(st, spot, v) {
					return placed, false
				}
				placed++
			}
		}
	}
	return placed, true
}

func (s *logicSolver) cageSubsets(st logicState) (int, bool) {
	found := 0
	for _, cells := range s.cells {
		open := make([]int, 0, len(cells))
		for _, c := range cells {
			if st.vals[c] == 0 {
				open = append(open, c)
			}
		}
		for mask := 1; mask < 1<<len(open)-1; mask++ {
			k := bits.OnesCount(uint(mask))
			if k < 2 {
				continue
			}
			var union uint16
			for j, c := range open {
				if mask&(1<<j) != 0 {
					union |= st.cand[c]
				}
			}
			if bits.OnesCount16(union) > k {
				continue
			}
			if bits.OnesCount16(union) < k {
				return found, false
			}
			removed := false
			for j, c := range open {
				if mask&(1<<j) == 0 && st.cand[c]&union != 0 {
					st.cand[c] &^= union
					removed = true
					if st.cand[c] == 0 {
						return found, false
					}
				}
			}
			if removed {
				found++
			}
		}
	}
	return found, true
}

func (s *logicSolver) rippleReach(st logicState) (int, bool) {
	found := 0
	for i, cells := range s.cells {
		for v := 2; v <= s.size[i]; v++ {
			bit := uint16(1) << v
			spots := make([]int, 0, len(cells))
			for _, c := range cells {
				if st.vals[c] == v {
					spots = spots[:0]
					break
				}
				if st.vals[c] == 0 && st.cand[c]&bit != 0 {
					spots = append(spots, c)
				}
			}
			if len(spots) < 2 {
				continue
			}
			for x := range st.vals {
				if st.vals[x] != 0 || s.cage[x] == i || st.cand[x]&bit == 0 {
					continue
				}
				all := true
				for _, sp := range spots {
					if !s.sees(sp, x, v) {
						all = false
						break
					}
				}
				if all {
					st.cand[x] &^= bit
					found++
					if st.cand[x] == 0 {
						return found, false
					}
				}
			}
		}
	}
	return found, true
}

func (s *logicSolver) contradiction(st logicState) (int, bool) {
	for c, v := range st.vals {
		if v != 0 {
			continue
		}
		for d := 1; d <= s.size[s.cage[c]]; d++ {
			bit := uint16(1) << d
			if st.cand[c]&bit == 0 {
				continue
			}
			trial := s.clone(st)
			if s.place(trial, c, d) && s.propagate(trial) {
				continue
			}
			st.cand[c] &^= bit
			return 1, st.cand[c] != 0
		}
	}
	return 0, true
}

func (s *logicSolver) propagate(st logicState) bool {
	for !s.solved(st) {
		progressed := false
		for t := range techContradiction {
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
	return true
}

func (s *logicSolver) count(ctx context.Context, st logicState, limit int) int {
	if ctx.Err() != nil {
		return -1
	}
	if !s.propagateSingles(st) {
		return 0
	}
	cell, best := -1, 17
	for c, v := range st.vals {
		if n := bits.OnesCount16(st.cand[c]); v == 0 && n < best {
			cell, best = c, n
		}
	}
	if cell < 0 {
		return 1
	}
	total := 0
	for cand := st.cand[cell]; cand != 0 && total < limit; cand &= cand - 1 {
		trial := s.clone(st)
		if !s.place(trial, cell, bits.TrailingZeros16(cand)) {
			continue
		}
		n := s.count(ctx, trial, limit-total)
		if n < 0 {
			return n
		}
		total += n
	}
	return total
}

func (s *logicSolver) propagateSingles(st logicState) bool {
	for {
		placed, ok := s.nakedSingles(st)
		if !ok {
			return false
		}
		hidden, ok := s.hiddenSingles(st)
		if !ok {
			return false
		}
		if placed+hidden == 0 {
			return true
		}
	}
}

func (s *logicSolver) fill(st logicState, rng *rand.Rand, budget *int) (logicState, bool) {
	if *budget <= 0 || !s.propagateSingles(st) {
		return st, false
	}
	*budget--
	cell, best, ties := -1, 17, 0
	for c, v := range st.vals {
		if v != 0 {
			continue
		}
		n := bits.OnesCount16(st.cand[c])
		if n < best {
			cell, best, ties = c, n, 1
		} else if n == best {
			ties++
			if rng.IntN(ties) == 0 {
				cell = c
			}
		}
	}
	if cell < 0 {
		return st, true
	}
	values := make([]int, 0, best)
	for cand := st.cand[cell]; cand != 0; cand &= cand - 1 {
		values = append(values, bits.TrailingZeros16(cand))
	}
	rng.Shuffle(len(values), func(i, j int) { values[i], values[j] = values[j], values[i] })
	for _, v := range values {
		trial := s.clone(st)
		if !s.place(trial, cell, v) {
			continue
		}
		if done, ok := s.fill(trial, rng, budget); ok {
			return done, true
		}
	}
	return st, false
}
