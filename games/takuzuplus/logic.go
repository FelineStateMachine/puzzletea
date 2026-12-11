package takuzuplus

func relationForValues(a, b rune) rune {
	if a == b {
		return relationSame
	}
	return relationDiff
}

func relationSatisfied(kind, a, b rune) bool {
	switch kind {
	case relationSame:
		return a == b
	case relationDiff:
		return a != b
	default:
		return true
	}
}

func checkRelations(g grid, rels relations) bool {
	for y, row := range rels.horizontal {
		for x, rel := range row {
			if rel == relationNone || g[y][x] == emptyCell || g[y][x+1] == emptyCell {
				continue
			}
			if !relationSatisfied(rel, g[y][x], g[y][x+1]) {
				return false
			}
		}
	}
	for y, row := range rels.vertical {
		for x, rel := range row {
			if rel == relationNone || g[y][x] == emptyCell || g[y+1][x] == emptyCell {
				continue
			}
			if !relationSatisfied(rel, g[y][x], g[y+1][x]) {
				return false
			}
		}
	}
	return true
}
