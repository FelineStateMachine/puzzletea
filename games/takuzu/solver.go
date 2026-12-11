package takuzu

import (
	"math/bits"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

// lineSolver counts Takuzu solutions using bitmask line patterns.
//
// Every row and column must be one of a small set of valid lines (balanced,
// no three equal in a row). For each line the solver intersects the valid
// patterns that agree with the cells already known; cells that take the same
// value in every compatible pattern are forced. Propagating these forced
// cells across rows and columns until nothing changes resolves most cells
// without branching, so uniqueness checks on 12x12 and 14x14 grids visit a
// tiny fraction of the nodes a cell-by-cell backtracker needs.
//
// The solver is exact: it reports the same counts (up to limit) as a plain
// backtracking search under the Takuzu rules, including distinct rows and
// distinct columns.
type lineSolver struct {
	size     int
	full     uint16
	patterns []uint16
	cache    map[uint64]lineInfo

	// Optional pair constraints between neighbors in a line. Bit i of
	// rowSame[y] requires cells i and i+1 of row y to be equal; rowDiff
	// requires them to differ. colSame and colDiff do the same down a
	// column. Plain Takuzu leaves them zero.
	rowSame, rowDiff [maxSolverSize]uint16
	colSame, colDiff [maxSolverSize]uint16
}

// lineInfo summarizes the valid patterns compatible with a partial line.
type lineInfo struct {
	forcedOne  uint16 // unknown cells that are 1 in every compatible pattern
	forcedZero uint16 // unknown cells that are 0 in every compatible pattern
	count      int    // number of compatible patterns
}

// solverState holds known cells as bitmasks. Bit x of rowOne[y] is set when
// cell (x, y) is 1; bit y of colOne[x] mirrors it. A cell is known when its
// bit is set in either the one or zero mask.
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

// validLinePatterns lists every balanced line of the given size with no three
// consecutive equal cells, encoded with bit i set when cell i is 1.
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
		// Bit i of changes is set when cells i and i+1 differ.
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

// propagate applies forced cells until a fixpoint. It returns false on a
// contradiction: a line with no compatible pattern, or two equal complete
// rows or columns.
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

// count returns the number of solutions reachable from st, stopping at limit.
func (s *lineSolver) count(st solverState, limit int) int {
	if !s.propagate(&st) {
		return 0
	}

	// Branch on the first unknown cell of the most constrained open line.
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

// countGrid counts solutions of g up to limit without modifying g.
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
