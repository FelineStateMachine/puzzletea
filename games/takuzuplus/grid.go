package takuzuplus

import (
	"strings"

	"github.com/FelineStateMachine/puzzletea/games/takuzu"
)

const (
	emptyCell = takuzu.EmptyCell
	zeroCell  = takuzu.ZeroCell
	oneCell   = takuzu.OneCell

	relationNone = takuzu.RelationNone
	relationSame = takuzu.RelationSame
	relationDiff = takuzu.RelationDiff
)

type grid [][]rune

type relations = takuzu.Relations

func (g grid) String() string {
	rows := make([]string, len(g))
	for i, row := range g {
		rows[i] = string(row)
	}
	return strings.Join(rows, "\n")
}

func (g grid) clone() grid {
	clone := make(grid, len(g))
	for y, row := range g {
		clone[y] = make([]rune, len(row))
		copy(clone[y], row)
	}
	return clone
}

func newRelations(size int) relations {
	return takuzu.NewRelations(size)
}
