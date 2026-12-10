package spellpuzzle

func canSpellWord(word string, bankCounts letterCounts) bool {
	counts := countLetters(word)
	for i, want := range counts {
		if want > bankCounts[i] {
			return false
		}
	}
	return true
}
