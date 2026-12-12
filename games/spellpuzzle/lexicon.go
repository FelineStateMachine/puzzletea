package spellpuzzle

import (
	_ "embed"
	"sort"
	"strings"
	"sync"
)

//go:embed twl06.txt
var rawLexicon string

type letterCounts [26]uint8

type lexiconWord struct {
	Text   string
	Counts letterCounts
}

type lexiconIndex struct {
	byLetters     map[uint32][]lexiconWord
	exact         map[string]struct{}
	seedsByLength map[int][]string
}

// lexicon parses the embedded word list on first use. Parsing takes about
// 140 ms and 50 MB, so programs that never play Spell Puzzle skip it.
var lexicon = sync.OnceValue(buildLexicon)

func buildLexicon() lexiconIndex {
	idx := lexiconIndex{
		byLetters:     map[uint32][]lexiconWord{},
		exact:         map[string]struct{}{},
		seedsByLength: map[int][]string{},
	}

	for line := range strings.SplitSeq(rawLexicon, "\n") {
		word := strings.ToUpper(strings.TrimSpace(line))
		if word == "" || !isAlphaWord(word) {
			continue
		}
		counts := countLetters(word)
		letters := letterSet(counts)
		idx.byLetters[letters] = append(idx.byLetters[letters], lexiconWord{
			Text:   word,
			Counts: counts,
		})
		idx.exact[word] = struct{}{}
		if len(word) >= 3 && len(word) <= 9 {
			idx.seedsByLength[len(word)] = append(idx.seedsByLength[len(word)], word)
		}
	}
	return idx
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
	byLetters := lexicon().byLetters
	for letters := bankLetters; letters != 0; letters = (letters - 1) & bankLetters {
		for _, word := range byLetters[letters] {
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
	_, ok := lexicon().exact[word]
	return ok
}
