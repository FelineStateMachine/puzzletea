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
