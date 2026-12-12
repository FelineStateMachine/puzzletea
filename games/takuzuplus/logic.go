package takuzuplus

func relationForValues(a, b rune) rune {
	if a == b {
		return relationSame
	}
	return relationDiff
}
