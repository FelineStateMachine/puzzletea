package wordsearch

import (
	_ "embed"
	"strings"
)

// blocklist_ldnoobw_en.txt is a verbatim copy of the English list from
// https://github.com/LDNOOBW/List-of-Dirty-Naughty-Obscene-and-Otherwise-Bad-Words
// (commit 5faf2ba, CC BY 4.0). Refresh it by downloading the upstream "en"
// file over it. Multi-word phrases are ignored because puzzle words are
// single tokens.
//
//go:embed blocklist_ldnoobw_en.txt
var ldnoobwList string

// blocklist_extra.txt holds project-specific additions.
//
//go:embed blocklist_extra.txt
var extraBlocklist string

var blockedWords = parseBlocklist(ldnoobwList, extraBlocklist)

func init() {
	for length, words := range wordsByLength {
		wordsByLength[length] = filterBlocked(words)
	}
}

func parseBlocklist(sources ...string) map[string]struct{} {
	blocked := map[string]struct{}{}
	for _, src := range sources {
		for line := range strings.Lines(src) {
			word := strings.ToUpper(strings.TrimSpace(line))
			if word == "" || strings.HasPrefix(word, "#") || !isUpperAlpha(word) {
				continue
			}
			blocked[word] = struct{}{}
		}
	}
	return blocked
}

// isBlocked reports whether word, or its singular when it ends in S, is on
// the blocklist.
func isBlocked(word string) bool {
	if _, ok := blockedWords[word]; ok {
		return true
	}
	if stem, ok := strings.CutSuffix(word, "S"); ok {
		_, blocked := blockedWords[stem]
		return blocked
	}
	return false
}

func filterBlocked(words []string) []string {
	kept := words[:0:0]
	for _, w := range words {
		if !isBlocked(w) {
			kept = append(kept, w)
		}
	}
	return kept
}

func isUpperAlpha(s string) bool {
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}
