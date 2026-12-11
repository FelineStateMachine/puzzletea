package netwalk

// deductionResult describes how far local edge reasoning gets on a puzzle.
// Each tile keeps the set of orientations that still fit its neighbors: a
// connector may not point off the board or into an empty cell, and two
// neighbors must agree on whether the edge between them is used. Rounds
// repeat until nothing changes.
type deductionResult struct {
	// unresolved counts tiles that still have more than one orientation
	// once edge reasoning stalls; solving them needs lookahead or guessing.
	unresolved int
	// passes counts rounds that removed at least one orientation: the
	// length of the longest chain of forced moves.
	passes int
	// initialChoices counts orientations open across all tiles before any
	// neighbor reasoning, after the board edge and empty cells are applied.
	initialChoices int
}

func deducePuzzle(p Puzzle) deductionResult {
	domains := make([][][]directionMask, p.Size)
	for y := range p.Size {
		domains[y] = make([][]directionMask, p.Size)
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
			options := make([]directionMask, 0, 4)
			for _, rot := range uniqueRotations(t.BaseMask) {
				mask := rotateMask(t.BaseMask, rot)
				if mask&blocked == 0 {
					options = append(options, mask)
				}
			}
			domains[y][x] = options
		}
	}

	var result deductionResult
	for y := range p.Size {
		for x := range p.Size {
			result.initialChoices += len(domains[y][x])
		}
	}

	// Rounds are synchronous: every tile is checked against its neighbors'
	// options from the previous round, so the round count is the depth of
	// the longest chain of forced moves, whatever the scan order.
	previous := make([][][]directionMask, p.Size)
	for y := range p.Size {
		previous[y] = make([][]directionMask, p.Size)
	}
	for {
		for y := range p.Size {
			for x := range p.Size {
				previous[y][x] = append(previous[y][x][:0], domains[y][x]...)
			}
		}
		changed := false
		for y := range p.Size {
			for x := range p.Size {
				if len(domains[y][x]) < 2 {
					continue
				}
				if pruneDomain(p, previous, domains, x, y) {
					changed = true
				}
			}
		}
		if !changed {
			break
		}
		result.passes++
	}

	for y := range p.Size {
		for x := range p.Size {
			if len(domains[y][x]) > 1 {
				result.unresolved++
			}
		}
	}
	return result
}

// pruneDomain drops orientations of the tile at (x, y) whose use of an edge
// no orientation of the neighbor across that edge, as listed in previous,
// can match.
func pruneDomain(p Puzzle, previous, domains [][][]directionMask, x, y int) bool {
	var supported [4][2]bool
	for i, dir := range directions {
		nx, ny := x+dir.dx, y+dir.dy
		if !p.activeAt(nx, ny) {
			supported[i][0] = true
			continue
		}
		for _, mask := range previous[ny][nx] {
			if mask&dir.opp != 0 {
				supported[i][1] = true
			} else {
				supported[i][0] = true
			}
		}
	}

	kept := domains[y][x][:0]
	for _, mask := range domains[y][x] {
		ok := true
		for i, dir := range directions {
			uses := 0
			if mask&dir.bit != 0 {
				uses = 1
			}
			if !supported[i][uses] {
				ok = false
				break
			}
		}
		if ok {
			kept = append(kept, mask)
		}
	}
	changed := len(kept) != len(domains[y][x])
	domains[y][x] = kept
	return changed
}
