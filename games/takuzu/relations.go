package takuzu

import (
	"strings"
	"sync"
)

// Relation clues sit between two neighboring cells in Takuzu+.
const (
	RelationNone rune = '.'
	RelationSame rune = '='
	RelationDiff rune = 'x'
)

// Relations holds the clues between neighbors: Horizontal[y][x] links
// (x, y) and (x+1, y), and Vertical[y][x] links (x, y) and (x, y+1). Plain
// Takuzu has none, so both are nil.
type Relations struct {
	Horizontal [][]rune
	Vertical   [][]rune
}

// NewRelations returns an empty set of relation clues for a size x size grid.
func NewRelations(size int) Relations {
	return Relations{
		Horizontal: newRelationRows(size, max(size-1, 0)),
		Vertical:   newRelationRows(max(size-1, 0), size),
	}
}

func newRelationRows(rows, cols int) [][]rune {
	out := make([][]rune, rows)
	for y := range out {
		out[y] = make([]rune, cols)
		for x := range out[y] {
			out[y][x] = RelationNone
		}
	}
	return out
}

func (r Relations) present() bool {
	return r.Horizontal != nil
}

func (r Relations) Clone() Relations {
	clone := NewRelations(len(r.Horizontal))
	for y := range r.Horizontal {
		copy(clone.Horizontal[y], r.Horizontal[y])
	}
	for y := range r.Vertical {
		copy(clone.Vertical[y], r.Vertical[y])
	}
	return clone
}

// Count is the number of relation clues.
func (r Relations) Count() int {
	total := 0
	for _, rows := range [][][]rune{r.Horizontal, r.Vertical} {
		for _, row := range rows {
			for _, value := range row {
				if value != RelationNone {
					total++
				}
			}
		}
	}
	return total
}

// RelationSatisfied reports whether a and b meet the clue kind. A missing
// clue is always met.
func RelationSatisfied(kind, a, b rune) bool {
	switch kind {
	case RelationSame:
		return a == b
	case RelationDiff:
		return a != b
	default:
		return true
	}
}

func encodeRelationRows(rows [][]rune) string {
	lines := make([]string, len(rows))
	for y, row := range rows {
		lines[y] = string(row)
	}
	return strings.Join(lines, "\n")
}

func decodeRelationRows(s string, rows, cols int) [][]rune {
	out := newRelationRows(rows, cols)
	parsed := strings.Split(s, "\n")
	for y := range out {
		if y >= len(parsed) {
			continue
		}
		runes := []rune(parsed[y])
		for x := 0; x < cols && x < len(runes); x++ {
			out[y][x] = runes[x]
		}
	}
	return out
}

var pairSolverPools = func() map[int]*sync.Pool {
	pools := make(map[int]*sync.Pool)
	for size := 2; size <= maxSolverSize; size += 2 {
		pools[size] = &sync.Pool{New: func() any { return NewPairSolver(size) }}
	}
	return pools
}()

// AcquirePairSolver returns a pooled solver for size that holds rels, or
// false for a size the solver does not support. Release it when done.
func AcquirePairSolver(size int, rels Relations) (*PairSolver, bool) {
	pool, ok := pairSolverPools[size]
	if !ok {
		return nil, false
	}
	solver := pool.Get().(*PairSolver)
	for y := range size {
		for x := range size - 1 {
			rel := rels.Horizontal[y][x]
			solver.SetPair(true, x, y, rel == RelationSame, rel == RelationDiff)
		}
	}
	for y := range size - 1 {
		for x := range size {
			rel := rels.Vertical[y][x]
			solver.SetPair(false, x, y, rel == RelationSame, rel == RelationDiff)
		}
	}
	return solver, true
}

// Release returns a solver from AcquirePairSolver to its pool.
func (p *PairSolver) Release() {
	pairSolverPools[p.s.size].Put(p)
}
