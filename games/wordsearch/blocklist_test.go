package wordsearch

import "testing"

func TestDictionaryHasNoBlockedWords(t *testing.T) {
	for length, words := range wordsByLength {
		for _, w := range words {
			if isBlocked(w) {
				t.Errorf("length %d bucket still holds blocked word %q", length, w)
			}
		}
	}
}

func TestBlocklistCatchesKnownTerms(t *testing.T) {
	for _, w := range []string{"FUCK", "PORN", "TITS", "MILFS", "XNXX", "VIAGRA"} {
		if !isBlocked(w) {
			t.Errorf("isBlocked(%q) = false, want true", w)
		}
	}
	for _, w := range []string{"BASS", "CLASSIC", "PASSAGE", "ASSEMBLY", "SCUNTHORPE", "HELLO"} {
		if isBlocked(w) {
			t.Errorf("isBlocked(%q) = true, want false", w)
		}
	}
}

func TestBlocklistKeepsEnoughWords(t *testing.T) {
	// The hardest band draws 15 words; every length bucket must stay far
	// above that so selection keeps its variety.
	for length := 3; length <= 10; length++ {
		if n := len(wordsByLength[length]); n < 200 {
			t.Errorf("length %d bucket has %d words, want at least 200", length, n)
		}
	}
}
