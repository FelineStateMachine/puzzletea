package seedhash

import (
	"hash/fnv"
	"testing"
)

func TestSumJoinsPartsWithNUL(t *testing.T) {
	h := fnv.New64a()
	h.Write([]byte("seed\x00game\x00mode"))
	if got, want := Sum("seed", "game", "mode"), h.Sum64(); got != want {
		t.Fatalf("Sum = %d, want %d", got, want)
	}
}

func TestRandIsDeterministic(t *testing.T) {
	a, b := Rand("hello"), Rand("hello")
	for range 10 {
		if a.Uint64() != b.Uint64() {
			t.Fatal("same seed gave different streams")
		}
	}
}

func TestPickIsStableWhenOtherItemsChange(t *testing.T) {
	key := func(s string) []string { return []string{s} }
	items := []string{"a", "b", "c", "d"}
	for _, seed := range []string{"1", "2", "3", "4", "5"} {
		winner, ok := Pick(seed, items, key)
		if !ok {
			t.Fatal("no winner")
		}
		var rest []string
		for _, item := range items {
			if item == winner || item != items[0] {
				rest = append(rest, item)
			}
		}
		if again, _ := Pick(seed, rest, key); again != winner {
			t.Fatalf("seed %s: winner %s changed to %s after removing a loser", seed, winner, again)
		}
	}
	if _, ok := Pick("x", []string(nil), key); ok {
		t.Fatal("empty list picked something")
	}
}
