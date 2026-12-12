package takuzu

import (
	"math/bits"
	"math/rand/v2"
	"sync"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

type lineSolver struct {
	size  int
	full  uint16
	lines *lineTable
	cache []lineCacheEntry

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

	// dirtyRows and dirtyCols mark lines that gained a cell since propagate
	// last saw them. A line propagate has already applied stays fixed until
	// a crossing line fills one of its cells, so propagate checks only these.
	dirtyRows, dirtyCols uint16
}

const maxSolverSize = 16

func newLineSolver(size int) *lineSolver {
	return &lineSolver{
		size:  size,
		full:  uint16(1<<size - 1),
		lines: lineTables[size/2](),
	}
}

// plainSolverPools keep solvers without relation clues, by size/2, so their
// line caches stay warm across the many grades of one generation.
var plainSolverPools [maxSolverSize/2 + 1]sync.Pool

func acquireLineSolver(size int) *lineSolver {
	if s, ok := plainSolverPools[size/2].Get().(*lineSolver); ok {
		return s
	}
	return newLineSolver(size)
}

func releaseLineSolver(s *lineSolver) {
	plainSolverPools[s.size/2].Put(s)
}

// lineTable lists the valid line patterns of one size, with bitsets over
// pattern indexes so a line's candidates are found with word-wide ANDs
// instead of a scan of every pattern.
type lineTable struct {
	patterns []uint16
	words    int
	// oneAt[i] holds the patterns with a one in cell i, and changeAt[i]
	// those whose cells i and i+1 differ. Each is words long.
	oneAt, changeAt [maxSolverSize][]uint64
}

const maxLineWords = 21 // 1296 valid lines of 16 cells

var lineTables = func() (out [maxSolverSize/2 + 1]func() *lineTable) {
	for half := range out {
		out[half] = sync.OnceValue(func() *lineTable { return newLineTable(2 * half) })
	}
	return out
}()

func newLineTable(size int) *lineTable {
	t := &lineTable{patterns: validLinePatterns(size)}
	t.words = (len(t.patterns) + 63) / 64
	for i := range size {
		t.oneAt[i] = make([]uint64, t.words)
		t.changeAt[i] = make([]uint64, t.words)
	}
	for k, p := range t.patterns {
		changes := p ^ p>>1
		for i := range size {
			if p&(1<<i) != 0 {
				t.oneAt[i][k/64] |= 1 << (k % 64)
			}
			if changes&(1<<i) != 0 {
				t.changeAt[i][k/64] |= 1 << (k % 64)
			}
		}
	}
	return t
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

// match sets out to the patterns that fit one, zero, same and diff and
// returns how many there are.
func (t *lineTable) match(out *[maxLineWords]uint64, one, zero, same, diff uint16) int {
	m := out[:t.words]
	for w := range m {
		m[w] = ^uint64(0)
	}
	if r := len(t.patterns) % 64; r != 0 {
		m[t.words-1] = 1<<r - 1
	}
	for b := one; b != 0; b &= b - 1 {
		andWords(m, t.oneAt[bits.TrailingZeros16(b)])
	}
	for b := zero; b != 0; b &= b - 1 {
		andNotWords(m, t.oneAt[bits.TrailingZeros16(b)])
	}
	for b := same; b != 0; b &= b - 1 {
		andNotWords(m, t.changeAt[bits.TrailingZeros16(b)])
	}
	for b := diff; b != 0; b &= b - 1 {
		andWords(m, t.changeAt[bits.TrailingZeros16(b)])
	}
	count := 0
	for _, w := range m {
		count += bits.OnesCount64(w)
	}
	return count
}

// forced returns the cells of unknown that every pattern in the non-empty
// set m fills with a one, and those it fills with a zero.
func (t *lineTable) forced(m []uint64, unknown uint16) (one, zero uint16) {
	for b := unknown; b != 0; b &= b - 1 {
		i := bits.TrailingZeros16(b)
		if !intersects(m, t.oneAt[i], false) {
			zero |= 1 << i
		} else if !intersects(m, t.oneAt[i], true) {
			one |= 1 << i
		}
	}
	return one, zero
}

// intersects reports whether m shares a pattern with b, or with the
// complement of b when not is set.
func intersects(m, b []uint64, not bool) bool {
	for w := range m {
		if not && m[w]&^b[w] != 0 || !not && m[w]&b[w] != 0 {
			return true
		}
	}
	return false
}

func andWords(m, b []uint64) {
	for w := range m {
		m[w] &= b[w]
	}
}

func andNotWords(m, b []uint64) {
	for w := range m {
		m[w] &^= b[w]
	}
}

func (s *lineSolver) stateFromGrid(g grid) (solverState, bool) {
	st := solverState{dirtyRows: s.full, dirtyCols: s.full}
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

// lineCacheBits sizes a solver's direct-mapped line cache. A colliding line
// overwrites the slot, so pooled solvers that live across many puzzles stay
// bounded, and a lookup is a multiply and one load instead of a map probe.
const lineCacheBits = 13

// lineCacheEntry stores its key plus one, so the zero entry is empty: one and
// zero never overlap, so no real key is all ones.
type lineCacheEntry struct {
	tag  uint64
	info lineInfo
}

func (s *lineSolver) info(one, zero, same, diff uint16) lineInfo {
	key := uint64(one)<<48 | uint64(zero)<<32 | uint64(same)<<16 | uint64(diff)
	if s.cache == nil {
		s.cache = make([]lineCacheEntry, 1<<lineCacheBits)
	}
	slot := &s.cache[(key*0x9E3779B97F4A7C15)>>(64-lineCacheBits)]
	if slot.tag == key+1 {
		return slot.info
	}

	var match [maxLineWords]uint64
	info := lineInfo{count: s.lines.match(&match, one, zero, same, diff)}
	if info.count > 0 {
		info.forcedOne, info.forcedZero = s.lines.forced(match[:s.lines.words], s.full&^(one|zero))
	}
	*slot = lineCacheEntry{tag: key + 1, info: info}
	return info
}

func (s *lineSolver) rowInfo(st *solverState, y int) lineInfo {
	return s.info(st.rowOne[y], st.rowZero[y], s.rowSame[y], s.rowDiff[y])
}

func (s *lineSolver) colInfo(st *solverState, x int) lineInfo {
	return s.info(st.colOne[x], st.colZero[x], s.colSame[x], s.colDiff[x])
}

func (s *lineSolver) propagate(st *solverState) bool {
	for st.dirtyRows|st.dirtyCols != 0 {
		rows := st.dirtyRows
		st.dirtyRows = 0
		for ; rows != 0; rows &= rows - 1 {
			y := bits.TrailingZeros16(rows)
			info := s.rowInfo(st, y)
			if info.count == 0 {
				return false
			}
			st.rowOne[y] |= info.forcedOne
			st.rowZero[y] |= info.forcedZero
			for m := info.forcedOne; m != 0; m &= m - 1 {
				st.colOne[bits.TrailingZeros16(m)] |= 1 << y
			}
			for m := info.forcedZero; m != 0; m &= m - 1 {
				st.colZero[bits.TrailingZeros16(m)] |= 1 << y
			}
			st.dirtyCols |= info.forcedOne | info.forcedZero
		}
		cols := st.dirtyCols
		st.dirtyCols = 0
		for ; cols != 0; cols &= cols - 1 {
			x := bits.TrailingZeros16(cols)
			info := s.colInfo(st, x)
			if info.count == 0 {
				return false
			}
			st.colOne[x] |= info.forcedOne
			st.colZero[x] |= info.forcedZero
			for m := info.forcedOne; m != 0; m &= m - 1 {
				st.rowOne[bits.TrailingZeros16(m)] |= 1 << x
			}
			for m := info.forcedZero; m != 0; m &= m - 1 {
				st.rowZero[bits.TrailingZeros16(m)] |= 1 << x
			}
			st.dirtyRows |= info.forcedOne | info.forcedZero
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
		s.fill(&next, true, y, boolMask(one, 1<<x), boolMask(!one, 1<<x))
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

// LogicSolves reports whether the human techniques, signs included, finish
// g without needing a technique harder than hardest, which is a
// hardest_technique metric value.
func (p *PairSolver) LogicSolves(g [][]rune, hardest int) bool {
	grade := p.s.gradeLogic(grid(g))
	return grade.Solved && int(grade.Hardest) <= hardest
}

// randomSolution fills st with a random solution by depth-first search. It
// gives up, returning false, once *budget nodes are spent.
func (s *lineSolver) randomSolution(st *solverState, rng *rand.Rand, budget *int) bool {
	if *budget <= 0 {
		return false
	}
	*budget--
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
		if s.randomSolution(&next, rng, budget) {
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
