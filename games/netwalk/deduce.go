package netwalk

import "math/bits"

// maskSet is a cell's domain: bit m is set when connection mask m is still a
// possible orientation for the tile. Domains live in a flat slice indexed by
// y*size+x, so pruning is a handful of bitwise ops per cell.
type maskSet uint16

// withDir[i] holds every connection mask that opens toward directions[i].
var withDir = func() [4]maskSet {
	var sets [4]maskSet
	for i, dir := range directions {
		for m := range 16 {
			if directionMask(m)&dir.bit != 0 {
				sets[i] |= 1 << m
			}
		}
	}
	return sets
}()

// oppositeDir[i] is the index of the direction opposite directions[i].
var oppositeDir = [4]int{2, 3, 0, 1}

func (s maskSet) size() int { return bits.OnesCount16(uint16(s)) }

// only returns the single mask in a one-element set.
func (s maskSet) only() directionMask { return directionMask(bits.TrailingZeros16(uint16(s))) }

type deductionResult struct {
	unresolved     int
	passes         int
	initialChoices int
}

func deducePuzzle(p Puzzle) deductionResult {
	domains := initialDomains(p)

	var result deductionResult
	for _, d := range domains {
		result.initialChoices += d.size()
	}

	previous := make([]maskSet, len(domains))
	for {
		changed, _ := pruneDomains(p, previous, domains)
		if !changed {
			break
		}
		result.passes++
	}

	for _, d := range domains {
		if d.size() > 1 {
			result.unresolved++
		}
	}
	return result
}

func initialDomains(p Puzzle) []maskSet {
	domains := make([]maskSet, p.Size*p.Size)
	for y := range p.Size {
		for x := range p.Size {
			t := p.Tiles[y][x]
			if !isActive(t) {
				continue
			}
			blocked := directionMask(0)
			for _, dir := range directions {
				if !p.activeAt(x+dir.dx, y+dir.dy) {
					blocked |= dir.bit
				}
			}
			var options maskSet
			for rot := range uint8(4) {
				if mask := rotateMask(t.BaseMask, rot); mask&blocked == 0 {
					options |= 1 << mask
				}
			}
			domains[y*p.Size+x] = options
		}
	}
	return domains
}

// pruneDomains runs one synchronous pass: every open cell is filtered against
// its neighbors' domains as they stood at the start of the pass, so the pass
// count stays a stable difficulty signal.
func pruneDomains(p Puzzle, previous, domains []maskSet) (changed, ok bool) {
	copy(previous, domains)
	ok = true
	for y := range p.Size {
		for x := range p.Size {
			i := y*p.Size + x
			if domains[i].size() < 2 {
				continue
			}
			kept := pruneDomain(p, previous, domains[i], x, y)
			if kept != domains[i] {
				domains[i] = kept
				changed = true
				if kept == 0 {
					ok = false
				}
			}
		}
	}
	return changed, ok
}

func pruneDomain(p Puzzle, previous []maskSet, domain maskSet, x, y int) maskSet {
	for i, dir := range directions {
		nx, ny := x+dir.dx, y+dir.dy
		if !p.activeAt(nx, ny) {
			domain &^= withDir[i]
			continue
		}
		neighbor := previous[ny*p.Size+nx]
		facing := withDir[oppositeDir[i]]
		if neighbor&facing == 0 {
			domain &^= withDir[i]
		}
		if neighbor&^facing == 0 {
			domain &= withDir[i]
		}
	}
	return domain
}
