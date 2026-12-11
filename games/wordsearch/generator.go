package wordsearch

import (
	"math/rand/v2"
	"sort"
	"strings"
)

type placementStats struct {
	TargetWords      int
	PlacedWords      int
	FailedWords      int
	RandomAttempts   int
	FallbackAttempts int
	FallbackUsed     int
	FallbackPlaced   int
}

func (s placementStats) SuccessRate() float64 {
	if s.TargetWords == 0 {
		return 1
	}
	return float64(s.PlacedWords) / float64(s.TargetWords)
}

func (s placementStats) AttemptsPerWord() float64 {
	if s.TargetWords == 0 {
		return 0
	}
	attempts := s.RandomAttempts + s.FallbackAttempts
	return float64(attempts) / float64(s.TargetWords)
}

type placementAttemptStats struct {
	RandomAttempts   int
	FallbackAttempts int
	UsedFallback     bool
}

type wordBucketSampler struct {
	words     []string
	remaining int
	swaps     map[int]int
}

func (s *wordBucketSampler) resolve(pos int) int {
	if s.swaps == nil {
		return pos
	}
	if mapped, ok := s.swaps[pos]; ok {
		return mapped
	}
	return pos
}

func (s *wordBucketSampler) draw(rng *rand.Rand) string {
	drawPos := rng.IntN(s.remaining)
	wordIndex := s.resolve(drawPos)

	lastPos := s.remaining - 1
	lastIndex := s.resolve(lastPos)

	if drawPos != lastPos {
		if s.swaps == nil {
			s.swaps = map[int]int{}
		}
		s.swaps[drawPos] = lastIndex
	}

	if s.swaps != nil {
		delete(s.swaps, lastPos)
	}

	s.remaining--
	return s.words[wordIndex]
}

func generateWordSearchSeededWithStats(
	width,
	height,
	wordCount,
	minLen,
	maxLen int,
	allowedDirs []Direction,
	rng *rand.Rand,
) (grid, []Word, placementStats) {
	g := createEmptyGrid(height, width)
	words := selectWordsSeeded(wordCount, minLen, maxLen, rng)
	orderWordsForPlacement(words)

	placed := &wordIndex{words: make([]Word, 0, len(words))}
	stats := placementStats{TargetWords: len(words)}

	used := make(map[string]struct{}, len(words))
	for _, wordText := range words {
		used[wordText] = struct{}{}
	}

	for _, wordText := range words {
		wordText = unusedWordFor(g, wordText, used, rng)
		word, attemptStats := tryPlaceWordSeededWithFallback(g, placed, wordText, allowedDirs, 100, rng)

		stats.RandomAttempts += attemptStats.RandomAttempts
		stats.FallbackAttempts += attemptStats.FallbackAttempts
		if attemptStats.UsedFallback {
			stats.FallbackUsed++
		}

		if word == nil {
			stats.FailedWords++
			continue
		}

		stats.PlacedWords++
		if attemptStats.UsedFallback {
			stats.FallbackPlaced++
		}
	}

	fillEmptyCellsSeeded(g, placed, rng)

	return g, placed.words, stats
}

func unusedWordFor(g grid, text string, used map[string]struct{}, rng *rand.Rand) string {
	if wordOccurrences(g, text, 1) == 0 {
		return text
	}
	pool := wordsByLength[len(text)]
	for range 32 {
		candidate := pool[rng.IntN(len(pool))]
		if _, taken := used[candidate]; taken || wordOccurrences(g, candidate, 1) > 0 {
			continue
		}
		used[candidate] = struct{}{}
		return candidate
	}
	return text
}

func selectWordsSeeded(count, minLen, maxLen int, rng *rand.Rand) []string {
	if count <= 0 || minLen > maxLen {
		return nil
	}

	buckets := make([]wordBucketSampler, 0, maxLen-minLen+1)
	totalAvailable := 0

	for length := minLen; length <= maxLen; length++ {
		words, ok := wordsByLength[length]
		if !ok || len(words) == 0 {
			continue
		}

		buckets = append(buckets, wordBucketSampler{
			words:     words,
			remaining: len(words),
		})
		totalAvailable += len(words)
	}

	if totalAvailable == 0 {
		return nil
	}

	if count > totalAvailable {
		count = totalAvailable
	}

	selected := make([]string, 0, count)
	for range count {
		bucketIndex := pickBucketByRemaining(buckets, totalAvailable, rng)
		selected = append(selected, buckets[bucketIndex].draw(rng))
		totalAvailable--
	}

	return selected
}

func pickBucketByRemaining(buckets []wordBucketSampler, totalRemaining int, rng *rand.Rand) int {
	randomOffset := rng.IntN(totalRemaining)

	for i := range buckets {
		if randomOffset < buckets[i].remaining {
			return i
		}
		randomOffset -= buckets[i].remaining
	}

	return len(buckets) - 1
}

func orderWordsForPlacement(words []string) {
	sort.SliceStable(words, func(i, j int) bool {
		return len(words[i]) > len(words[j])
	})
}

func tryPlaceWordSeededWithFallback(
	g grid,
	placed *wordIndex,
	text string,
	allowedDirs []Direction,
	maxAttempts int,
	rng *rand.Rand,
) (*Word, placementAttemptStats) {
	if wordOccurrences(g, strings.ToUpper(text), 1) > 0 {
		return nil, placementAttemptStats{}
	}

	word, randomAttempts := tryPlaceWordSeededRandom(g, placed, text, allowedDirs, maxAttempts, rng)
	if word != nil {
		return word, placementAttemptStats{RandomAttempts: randomAttempts}
	}

	fallbackWord, fallbackAttempts := tryPlaceWordSeededFallback(g, placed, text, allowedDirs, rng)
	return fallbackWord, placementAttemptStats{
		RandomAttempts:   randomAttempts,
		FallbackAttempts: fallbackAttempts,
		UsedFallback:     fallbackAttempts > 0,
	}
}

func tryPlaceWordSeededRandom(g grid, placed *wordIndex, text string, allowedDirs []Direction, maxAttempts int, rng *rand.Rand) (*Word, int) {
	text = strings.ToUpper(text)
	if maxAttempts <= 0 || len(text) == 0 || len(allowedDirs) == 0 || len(g) == 0 || len(g[0]) == 0 {
		return nil, 0
	}

	height := len(g)
	width := len(g[0])

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		x := rng.IntN(width)
		y := rng.IntN(height)

		dir := allowedDirs[rng.IntN(len(allowedDirs))]
		dx, dy := dir.Vector()

		if !wordInBounds(x, y, dx, dy, len(text), width, height) {
			continue
		}
		if word := placeUniqueWordAt(g, placed, text, x, y, dir); word != nil {
			return word, attempt
		}
	}

	return nil, maxAttempts
}

func tryPlaceWordSeededFallback(g grid, placed *wordIndex, text string, allowedDirs []Direction, rng *rand.Rand) (*Word, int) {
	text = strings.ToUpper(text)
	if len(text) == 0 || len(allowedDirs) == 0 || len(g) == 0 || len(g[0]) == 0 {
		return nil, 0
	}

	height := len(g)
	width := len(g[0])

	dirs := append([]Direction(nil), allowedDirs...)
	rng.Shuffle(len(dirs), func(i, j int) {
		dirs[i], dirs[j] = dirs[j], dirs[i]
	})

	startX := rng.IntN(width)
	startY := rng.IntN(height)

	attempts := 0
	for _, dir := range dirs {
		dx, dy := dir.Vector()
		for yStep := range height {
			y := (startY + yStep) % height
			for xStep := range width {
				x := (startX + xStep) % width
				attempts++

				if !wordInBounds(x, y, dx, dy, len(text), width, height) {
					continue
				}
				if word := placeUniqueWordAt(g, placed, text, x, y, dir); word != nil {
					return word, attempts
				}
			}
		}
	}

	return nil, attempts
}

func wordInBounds(x, y, dx, dy, wordLen, width, height int) bool {
	endX := x + dx*(wordLen-1)
	endY := y + dy*(wordLen-1)
	return endX >= 0 && endX < width && endY >= 0 && endY < height
}

func canPlaceWordAt(g grid, text string, x, y, dx, dy int) bool {
	for i := range len(text) {
		cx := x + dx*i
		cy := y + dy*i
		existing := g.Get(cx, cy)
		want := rune(text[i])
		if existing != ' ' && existing != want {
			return false
		}
	}
	return true
}

func placeUniqueWordAt(g grid, placed *wordIndex, text string, x, y int, dir Direction) *Word {
	dx, dy := dir.Vector()
	if !canPlaceWordAt(g, text, x, y, dx, dy) {
		return nil
	}

	var filled []Position
	for i := range len(text) {
		pos := Position{X: x + dx*i, Y: y + dy*i}
		if g.Get(pos.X, pos.Y) == ' ' {
			g.Set(pos.X, pos.Y, rune(text[i]))
			filled = append(filled, pos)
		}
	}

	word := newWord(text, x, y, dx, dy, dir)
	placed.add(*word)
	for _, pos := range filled {
		if placed.repeatsThrough(g, pos.X, pos.Y) {
			placed.removeLast()
			for _, undo := range filled {
				g.Set(undo.X, undo.Y, ' ')
			}
			return nil
		}
	}
	return word
}

func newWord(text string, x, y, dx, dy int, dir Direction) *Word {
	endX := x + dx*(len(text)-1)
	endY := y + dy*(len(text)-1)

	return &Word{
		Text:      text,
		Start:     Position{X: x, Y: y},
		End:       Position{X: endX, Y: endY},
		Direction: dir,
		Found:     false,
	}
}

func fillEmptyCellsSeeded(g grid, placed *wordIndex, rng *rand.Rand) {
	letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

	for y := range g {
		for x := range g[y] {
			if g[y][x] != ' ' {
				continue
			}
			first := rng.IntN(len(letters))
			for shift := range len(letters) {
				g[y][x] = rune(letters[(first+shift)%len(letters)])
				if !placed.repeatsThrough(g, x, y) {
					break
				}
			}
		}
	}
}

type segment struct{ ax, ay, bx, by int }

func newSegment(ax, ay, bx, by int) segment {
	if by < ay || (by == ay && bx < ax) {
		return segment{bx, by, ax, ay}
	}
	return segment{ax, ay, bx, by}
}

type letterHit struct{ word, offset int }

type wordIndex struct {
	words    []Word
	segments []segment
	hits     [26][]letterHit
}

func (ix *wordIndex) add(word Word) {
	n := len(ix.words)
	ix.words = append(ix.words, word)
	ix.segments = append(ix.segments, newSegment(word.Start.X, word.Start.Y, word.End.X, word.End.Y))
	for i := range len(word.Text) {
		if c := int(word.Text[i]) - 'A'; c >= 0 && c < 26 {
			ix.hits[c] = append(ix.hits[c], letterHit{n, i})
		}
	}
}

func (ix *wordIndex) removeLast() {
	n := len(ix.words) - 1
	text := ix.words[n].Text
	for i := range len(text) {
		if c := int(text[i]) - 'A'; c >= 0 && c < 26 {
			ix.hits[c] = ix.hits[c][:len(ix.hits[c])-1]
		}
	}
	ix.words = ix.words[:n]
	ix.segments = ix.segments[:n]
}

func (ix *wordIndex) repeatsThrough(g grid, x, y int) bool {
	c := int(g.Get(x, y)) - 'A'
	if c < 0 || c >= 26 {
		return false
	}
	for _, hit := range ix.hits[c] {
		text := ix.words[hit.word].Text
		last := len(text) - 1
		for dir := Right; dir <= UpLeft; dir++ {
			dx, dy := dir.Vector()
			if hit.offset > 0 && g.Get(x-dx, y-dy) != rune(text[hit.offset-1]) {
				continue
			}
			if hit.offset < last && g.Get(x+dx, y+dy) != rune(text[hit.offset+1]) {
				continue
			}
			sx, sy := x-dx*hit.offset, y-dy*hit.offset
			if !textAt(g, text, sx, sy, dx, dy) {
				continue
			}
			if newSegment(sx, sy, sx+dx*last, sy+dy*last) != ix.segments[hit.word] {
				return true
			}
		}
	}
	return false
}

func textAt(g grid, text string, x, y, dx, dy int) bool {
	last := len(text) - 1
	if g.Get(x+dx*last, y+dy*last) != rune(text[last]) {
		return false
	}
	for i := range last {
		if g.Get(x+dx*i, y+dy*i) != rune(text[i]) {
			return false
		}
	}
	return true
}
