package netwalk

type deductionResult struct {
	unresolved     int
	passes         int
	initialChoices int
}

func deducePuzzle(p Puzzle) deductionResult {
	domains := initialDomains(p)

	var result deductionResult
	for y := range p.Size {
		for x := range p.Size {
			result.initialChoices += len(domains[y][x])
		}
	}

	previous := newDomainGrid(p.Size)
	for {
		changed, _ := pruneDomains(p, previous, domains)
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

func initialDomains(p Puzzle) [][][]directionMask {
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
	return domains
}

func newDomainGrid(size int) [][][]directionMask {
	grid := make([][][]directionMask, size)
	for y := range size {
		grid[y] = make([][]directionMask, size)
	}
	return grid
}

func pruneDomains(p Puzzle, previous, domains [][][]directionMask) (changed, ok bool) {
	for y := range p.Size {
		for x := range p.Size {
			previous[y][x] = append(previous[y][x][:0], domains[y][x]...)
		}
	}
	ok = true
	for y := range p.Size {
		for x := range p.Size {
			if len(domains[y][x]) < 2 {
				continue
			}
			if pruneDomain(p, previous, domains, x, y) {
				changed = true
				if len(domains[y][x]) == 0 {
					ok = false
				}
			}
		}
	}
	return changed, ok
}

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
