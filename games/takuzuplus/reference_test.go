package takuzuplus

import (
	"slices"

	"github.com/FelineStateMachine/puzzletea/games/takuzu"
)

// The cell-by-cell backtracker below is kept as a reference for checking
// the line-pattern PairSolver.

type mrvChoice struct {
	x, y  int
	vals  [2]rune
	count int
}

func relationAllowed(g grid, rels relations, x, y int, val rune) bool {
	if x > 0 {
		if rel := rels.Horizontal[y][x-1]; rel != relationNone && g[y][x-1] != emptyCell && !takuzu.RelationSatisfied(rel, g[y][x-1], val) {
			return false
		}
	}
	if x < len(g[y])-1 {
		if rel := rels.Horizontal[y][x]; rel != relationNone && g[y][x+1] != emptyCell && !takuzu.RelationSatisfied(rel, val, g[y][x+1]) {
			return false
		}
	}
	if y > 0 {
		if rel := rels.Vertical[y-1][x]; rel != relationNone && g[y-1][x] != emptyCell && !takuzu.RelationSatisfied(rel, g[y-1][x], val) {
			return false
		}
	}
	if y < len(g)-1 {
		if rel := rels.Vertical[y][x]; rel != relationNone && g[y+1][x] != emptyCell && !takuzu.RelationSatisfied(rel, val, g[y+1][x]) {
			return false
		}
	}
	return true
}

func canPlaceWithRelations(g grid, size, x, y int, val rune, rels relations) bool {
	return g[y][x] == emptyCell && lineAllows(g, size, x, y, val) && relationAllowed(g, rels, x, y, val)
}

func lineAllows(g grid, size, x, y int, val rune) bool {
	g[y][x] = val
	defer func() { g[y][x] = emptyCell }()
	row := make([]rune, size)
	col := make([]rune, size)
	for i := range size {
		row[i], col[i] = g[y][i], g[i][x]
	}
	return partialLineValid(row) && partialLineValid(col) &&
		!completesDuplicate(g, size, y, true) && !completesDuplicate(g, size, x, false)
}

func partialLineValid(line []rune) bool {
	counts := map[rune]int{}
	for i, v := range line {
		if v == emptyCell {
			continue
		}
		counts[v]++
		if counts[v] > len(line)/2 {
			return false
		}
		if i >= 2 && line[i-1] == v && line[i-2] == v {
			return false
		}
	}
	return true
}

func lineAt(g grid, size, i int, row bool) []rune {
	line := make([]rune, size)
	for j := range size {
		line[j] = g[j][i]
		if row {
			line[j] = g[i][j]
		}
	}
	return line
}

func completesDuplicate(g grid, size, i int, row bool) bool {
	line := lineAt(g, size, i, row)
	if slices.Contains(line, emptyCell) {
		return false
	}
	for j := range size {
		if j != i && slices.Equal(lineAt(g, size, j, row), line) {
			return true
		}
	}
	return false
}

func validSolution(g grid, size int, rels relations) bool {
	for i := range size {
		for _, row := range [2]bool{true, false} {
			if !partialLineValid(lineAt(g, size, i, row)) || completesDuplicate(g, size, i, row) {
				return false
			}
		}
	}
	return checkRelations(g, rels)
}

func selectMRVCell(g grid, size int, rels relations) mrvChoice {
	choice := mrvChoice{x: -1, y: -1, count: 3}
	for y := range size {
		for x := range size {
			if g[y][x] != emptyCell {
				continue
			}

			var vals [2]rune
			count := 0
			if canPlaceWithRelations(g, size, x, y, zeroCell, rels) {
				vals[count] = zeroCell
				count++
			}
			if canPlaceWithRelations(g, size, x, y, oneCell, rels) {
				vals[count] = oneCell
				count++
			}

			if count == 0 {
				return mrvChoice{x: x, y: y, count: 0}
			}
			if count < choice.count {
				choice = mrvChoice{x: x, y: y, vals: vals, count: count}
			}
		}
	}
	if choice.x < 0 {
		return mrvChoice{x: -1, y: -1, count: 0}
	}
	return choice
}

func countSolutions(g grid, size, limit int, rels relations) int {
	choice := selectMRVCell(g, size, rels)
	if choice.x < 0 {
		if validSolution(g, size, rels) {
			return 1
		}
		return 0
	}
	if choice.count == 0 {
		return 0
	}

	total := 0
	for i := range choice.count {
		val := choice.vals[i]
		g[choice.y][choice.x] = val
		total += countSolutions(g, size, limit-total, rels)
		g[choice.y][choice.x] = emptyCell
		if total >= limit {
			return total
		}
	}
	return total
}

func checkRelations(g grid, rels relations) bool {
	for y, row := range rels.Horizontal {
		for x, rel := range row {
			if rel == relationNone || g[y][x] == emptyCell || g[y][x+1] == emptyCell {
				continue
			}
			if !takuzu.RelationSatisfied(rel, g[y][x], g[y][x+1]) {
				return false
			}
		}
	}
	for y, row := range rels.Vertical {
		for x, rel := range row {
			if rel == relationNone || g[y][x] == emptyCell || g[y+1][x] == emptyCell {
				continue
			}
			if !takuzu.RelationSatisfied(rel, g[y][x], g[y+1][x]) {
				return false
			}
		}
	}
	return true
}
