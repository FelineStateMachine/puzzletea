package spellpuzzle

import (
	_ "embed"
	"sort"
	"strings"
)

//go:embed twl06.txt
var rawLexicon string

type letterCounts [26]uint8

type lexiconWord struct {
	Text   string
	Counts letterCounts
}

var (
	// wordsByLetters groups words by the set of distinct letters they use
	// (bit i set for letter 'A'+i), so spellableWords only visits words whose
	// letters all appear in the bank.
	wordsByLetters    map[uint32][]lexiconWord
	exactWordSet      map[string]struct{}
	seedWordsByLength map[int][]string
)

func init() {
	wordsByLetters = map[uint32][]lexiconWord{}
	exactWordSet = map[string]struct{}{}
	seedWordsByLength = map[int][]string{}

	lines := strings.Split(rawLexicon, "\n")
	for _, line := range lines {
		word := strings.ToUpper(strings.TrimSpace(line))
		if word == "" {
			continue
		}
		if !isAlphaWord(word) {
			continue
		}
		counts := countLetters(word)
		letters := letterSet(counts)
		wordsByLetters[letters] = append(wordsByLetters[letters], lexiconWord{
			Text:   word,
			Counts: counts,
		})
		exactWordSet[word] = struct{}{}
		if len(word) >= 3 && len(word) <= 9 {
			seedWordsByLength[len(word)] = append(seedWordsByLength[len(word)], word)
		}
	}
}

func isAlphaWord(word string) bool {
	for _, r := range word {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func countLetters(word string) letterCounts {
	var counts letterCounts
	for _, r := range word {
		counts[r-'A']++
	}
	return counts
}

func letterSet(counts letterCounts) uint32 {
	var set uint32
	for i, count := range counts {
		if count > 0 {
			set |= 1 << i
		}
	}
	return set
}

func spellableWords(bank string, minLen int) []string {
	counts := countLetters(bank)
	bankLetters := letterSet(counts)
	result := make([]string, 0, 64)
	seen := make(map[string]struct{})
	// Visit every non-empty subset of the bank's letters.
	for letters := bankLetters; letters != 0; letters = (letters - 1) & bankLetters {
		for _, word := range wordsByLetters[letters] {
			if len(word.Text) < minLen || len(word.Text) > len(bank) {
				continue
			}
			if !canSpellEntry(word, counts) {
				continue
			}
			if _, ok := seen[word.Text]; ok {
				continue
			}
			seen[word.Text] = struct{}{}
			result = append(result, word.Text)
		}
	}
	sort.Strings(result)
	return result
}

func canSpellEntry(word lexiconWord, counts letterCounts) bool {
	for i, want := range word.Counts {
		if want > counts[i] {
			return false
		}
	}
	return true
}

func isExactWord(word string) bool {
	_, ok := exactWordSet[word]
	return ok
}
