// Package seedhash turns seed strings into deterministic hashes and random
// sources. Daily, weekly, seeded and exported puzzles all derive their RNGs
// here, so the same seed always picks the same game and puzzle.
package seedhash

import (
	"hash/fnv"
	"math/rand/v2"
)

// Sum is the 64-bit FNV-1a hash of parts joined by NUL bytes.
func Sum(parts ...string) uint64 {
	h := fnv.New64a()
	for i, part := range parts {
		if i > 0 {
			h.Write([]byte{0})
		}
		h.Write([]byte(part))
	}
	return h.Sum64()
}

// New returns a PCG source seeded from s.
func New(s uint64) *rand.Rand {
	return rand.New(rand.NewPCG(s, ^s))
}

// Rand returns New(Sum(parts...)).
func Rand(parts ...string) *rand.Rand {
	return New(Sum(parts...))
}

// Pick chooses one item by rendezvous (highest random weight) hashing: each
// item scores Sum(seed, key(item)...) and the highest score wins. Adding or
// removing an item only changes the result for seeds that item would win.
func Pick[T any](seed string, items []T, key func(T) []string) (T, bool) {
	var best T
	var bestScore uint64
	found := false
	for _, item := range items {
		score := Sum(append([]string{seed}, key(item)...)...)
		if !found || score > bestScore {
			best, bestScore, found = item, score, true
		}
	}
	return best, found
}
