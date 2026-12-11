package takuzu

import (
	"math/bits"
	"math/rand/v2"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

type lineSolver struct {
	size     int
	full     uint16
	patterns []uint16
	cache    map[uint64]lineInfo

	rowSame, rowDiff [maxSolverSize]uint16
	colSame, colDiff [maxSolverSize]uint16
}

type lineInfo struct {
	forcedOne  uint16
	forcedZero uint16
	count      int
}

type solverState struct {
	rowOne, rowZero [maxSolverSize]uint16
	colOne, colZero [maxSolverSize]uint16
}

const maxSolverSize = 16

func newLineSolver(size int) *lineSolver {
	return &lineSolver{
		size:     size,
		full:     uint16(1<<size - 1),
		patterns: validLinePatterns(size),
		cache:    make(map[uint64]lineInfo),
	}
}

func validLinePatterns(size int) []uint16 {
	var out []uint16
	for p := range 1 << size {
		if bits.OnesCount(uint(p)) != size/2 {
			continue
		}
		ok := true
		for i := 0; i+2 < size; i++ {
			b := (p >> i) & 7
			if b == 0 || b == 7 {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, uint16(p))
		}
	}
	return out
}

func (s *lineSolver) stateFromGrid(g grid) (solverState, bool) {
	var st solverState
	for y := range s.size {
		for x := range s.size {
			switch g[y][x] {
			case oneCell:
				st.rowOne[y] |= 1 << x
				st.colOne[x] |= 1 << y
			case zeroCell:
				st.rowZero[y] |= 1 << x
				st.colZero[x] |= 1 << y
			case emptyCell:
			default:
				return st, false
			}
		}
	}
	return st, true
}

func (s *lineSolver) info(one, zero, same, diff uint16) lineInfo {
	key := uint64(one)<<48 | uint64(zero)<<32 | uint64(same)<<16 | uint64(diff)
	if info, ok := s.cache[key]; ok {
		return info
	}

	and, or := s.full, uint16(0)
	count := 0
	for _, p := range s.patterns {
		if p&one != one || p&zero != 0 {
			continue
		}
		changes := p ^ p>>1
		if changes&same != 0 || ^changes&diff != 0 {
			continue
		}
		and &= p
		or |= p
		count++
	}

	known := one | zero
	info := lineInfo{count: count}
	if count > 0 {
		info.forcedOne = and &^ known
		info.forcedZero = s.full &^ or &^ known
	}
	s.cache[key] = info
	return info
}

func (s *lineSolver) rowInfo(st *solverState, y int) lineInfo {
	return s.info(st.rowOne[y], st.rowZero[y], s.rowSame[y], s.rowDiff[y])
}

func (s *lineSolver) colInfo(st *solverState, x int) lineInfo {
	return s.info(st.colOne[x], st.colZero[x], s.colSame[x], s.colDiff[x])
}

func (s *lineSolver) propagate(st *solverState) bool {
	for changed := true; changed; {
		changed = false
		for y := range s.size {
			info := s.rowInfo(st, y)
			if info.count == 0 {
				return false
			}
			if info.forcedOne|info.forcedZero == 0 {
				continue
			}
			changed = true
			st.rowOne[y] |= info.forcedOne
			st.rowZero[y] |= info.forcedZero
			for m := info.forcedOne; m != 0; m &= m - 1 {
				st.colOne[bits.TrailingZeros16(m)] |= 1 << y
			}
			for m := info.forcedZero; m != 0; m &= m - 1 {
				st.colZero[bits.TrailingZeros16(m)] |= 1 << y
			}
		}
		for x := range s.size {
			info := s.colInfo(st, x)
			if info.count == 0 {
				return false
			}
			if info.forcedOne|info.forcedZero == 0 {
				continue
			}
			changed = true
			st.colOne[x] |= info.forcedOne
			st.colZero[x] |= info.forcedZero
			for m := info.forcedOne; m != 0; m &= m - 1 {
				st.rowOne[bits.TrailingZeros16(m)] |= 1 << x
			}
			for m := info.forcedZero; m != 0; m &= m - 1 {
				st.rowZero[bits.TrailingZeros16(m)] |= 1 << x
			}
		}
	}

	return s.distinctCompleteLines(&st.rowOne, &st.rowZero) &&
		s.distinctCompleteLines(&st.colOne, &st.colZero)
}

func (s *lineSolver) distinctCompleteLines(one, zero *[maxSolverSize]uint16) bool {
	for i := range s.size {
		if one[i]|zero[i] != s.full {
			continue
		}
		for j := i + 1; j < s.size; j++ {
			if one[j]|zero[j] == s.full && one[i] == one[j] {
				return false
			}
		}
	}
	return true
}

func (s *lineSolver) count(st solverState, limit int) int {
	if !s.propagate(&st) {
		return 0
	}

	bestLine, bestCount, bestIsRow := -1, 0, true
	for y := range s.size {
		if st.rowOne[y]|st.rowZero[y] == s.full {
			continue
		}
		info := s.rowInfo(&st, y)
		if bestLine < 0 || info.count < bestCount {
			bestLine, bestCount, bestIsRow = y, info.count, true
		}
	}
	for x := range s.size {
		if st.colOne[x]|st.colZero[x] == s.full {
			continue
		}
		info := s.colInfo(&st, x)
		if bestLine < 0 || info.count < bestCount {
			bestLine, bestCount, bestIsRow = x, info.count, false
		}
	}
	if bestLine < 0 {
		return 1
	}

	var x, y int
	if bestIsRow {
		y = bestLine
		x = bits.TrailingZeros16(s.full &^ (st.rowOne[y] | st.rowZero[y]))
	} else {
		x = bestLine
		y = bits.TrailingZeros16(s.full &^ (st.colOne[x] | st.colZero[x]))
	}

	total := 0
	for _, one := range [2]bool{false, true} {
		next := st
		if one {
			next.rowOne[y] |= 1 << x
			next.colOne[x] |= 1 << y
		} else {
			next.rowZero[y] |= 1 << x
			next.colZero[x] |= 1 << y
		}
		total += s.count(next, limit-total)
		if total >= limit {
			return total
		}
	}
	return total
}

func (s *lineSolver) countGrid(g grid, limit int) int {
	if limit <= 0 {
		return 0
	}
	st, ok := s.stateFromGrid(g)
	if !ok {
		return 0
	}
	return s.count(st, limit)
}

// PairSolver counts Takuzu solutions with extra equal and different
// constraints between neighboring cells, using the line-pattern solver.
// Reuse one solver for many counts on grids of the same size: it caches
// line results. It is not safe for concurrent use.
type PairSolver struct {
	s *lineSolver
}

func NewPairSolver(size int) *PairSolver {
	return &PairSolver{s: newLineSolver(size)}
}

// SetPair sets the constraint between (x, y) and its right neighbor when
// horizontal, or its lower neighbor otherwise: equal, different, or none
// when both are false.
func (p *PairSolver) SetPair(horizontal bool, x, y int, equal, different bool) {
	s := p.s
	if horizontal {
		bit := uint16(1) << x
		s.rowSame[y] = s.rowSame[y]&^bit | boolMask(equal, bit)
		s.rowDiff[y] = s.rowDiff[y]&^bit | boolMask(different, bit)
		return
	}
	bit := uint16(1) << y
	s.colSame[x] = s.colSame[x]&^bit | boolMask(equal, bit)
	s.colDiff[x] = s.colDiff[x]&^bit | boolMask(different, bit)
}

// Count returns the number of solutions of g, up to limit, that satisfy the
// Takuzu rules and every pair constraint. g is not modified.
func (p *PairSolver) Count(g [][]rune, limit int) int {
	return p.s.countGrid(grid(g), limit)
}

func boolMask(on bool, bit uint16) uint16 {
	if on {
		return bit
	}
	return 0
}

// AddLogicMetrics grades g with human techniques, signs included, and adds
// the logic_* and uses_* metrics that LogicDifficulty reads.
func (p *PairSolver) AddLogicMetrics(g [][]rune, metrics difficulty.Metrics) {
	addLogicMetrics(metrics, p.s.gradeLogic(grid(g)))
}

func (s *lineSolver) randomSolution(st *solverState, rng *rand.Rand) bool {
	if !s.propagate(st) {
		return false
	}
	bestLine, bestCount, bestIsRow, ties := -1, 0, true, 0
	for _, row := range [2]bool{true, false} {
		for i := range s.size {
			one, zero := st.colOne[i], st.colZero[i]
			if row {
				one, zero = st.rowOne[i], st.rowZero[i]
			}
			if one|zero == s.full {
				continue
			}
			info := s.colInfo(st, i)
			if row {
				info = s.rowInfo(st, i)
			}
			switch {
			case bestLine < 0 || info.count < bestCount:
				bestLine, bestCount, bestIsRow, ties = i, info.count, row, 1
			case info.count == bestCount:
				ties++
				if rng.IntN(ties) == 0 {
					bestLine, bestIsRow = i, row
				}
			}
		}
	}
	if bestLine < 0 {
		return true
	}

	unknown := s.full &^ (st.colOne[bestLine] | st.colZero[bestLine])
	if bestIsRow {
		unknown = s.full &^ (st.rowOne[bestLine] | st.rowZero[bestLine])
	}
	j := nthBit(unknown, rng.IntN(bits.OnesCount16(unknown)))
	x, y := j, bestLine
	if !bestIsRow {
		x, y = bestLine, j
	}
	first := rng.IntN(2) == 0
	for _, one := range [2]bool{first, !first} {
		next := *st
		s.fill(&next, true, y, boolMask(one, 1<<x), boolMask(!one, 1<<x))
		if s.randomSolution(&next, rng) {
			*st = next
			return true
		}
	}
	return false
}

func nthBit(m uint16, n int) int {
	for range n {
		m &= m - 1
	}
	return bits.TrailingZeros16(m)
}
