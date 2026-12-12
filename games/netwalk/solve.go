package netwalk

import (
	"math/bits"
	"slices"
)

func countSolutions(p Puzzle, limit int) int {
	if limit <= 0 {
		return 0
	}
	domains := initialDomains(p)
	return countSolutionsFrom(p, domains, make([]maskSet, len(domains)), limit)
}

func countSolutionsFrom(p Puzzle, domains, previous []maskSet, limit int) int {
	for {
		changed, ok := pruneDomains(p, previous, domains)
		if !ok {
			return 0
		}
		if !changed {
			break
		}
	}
	if !fixedTilesConsistent(p, domains) {
		return 0
	}

	best, bestLen := -1, 5
	for y := range p.Size {
		for x := range p.Size {
			if !p.activeAt(x, y) {
				continue
			}
			i := y*p.Size + x
			n := domains[i].size()
			if n == 0 {
				return 0
			}
			if n > 1 && n < bestLen {
				best, bestLen = i, n
			}
		}
	}
	if best < 0 {
		if allConnected(p, domains) {
			return 1
		}
		return 0
	}

	count := 0
	for rest := domains[best]; rest != 0; rest &= rest - 1 {
		branch := slices.Clone(domains)
		branch[best] = 1 << bits.TrailingZeros16(uint16(rest))
		count += countSolutionsFrom(p, branch, previous, limit-count)
		if count >= limit {
			return count
		}
	}
	return count
}

func fixedTilesConsistent(p Puzzle, domains []maskSet) bool {
	parent := make([]int, len(domains))
	for i := range parent {
		parent[i] = i
	}
	find := func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return parent[i]
	}
	fixed := func(x, y int) bool { return domains[y*p.Size+x].size() == 1 }
	size := make([]int, len(parent))
	open := make([]bool, len(parent))
	active := 0
	for y := range p.Size {
		for x := range p.Size {
			if !p.activeAt(x, y) {
				continue
			}
			active++
			if !fixed(x, y) {
				open[y*p.Size+x] = true
			}
		}
	}
	for y := range p.Size {
		for x := range p.Size {
			if !fixed(x, y) {
				continue
			}
			mask := domains[y*p.Size+x].only()
			for _, dir := range directions[1:3] {
				nx, ny := x+dir.dx, y+dir.dy
				if !p.activeAt(nx, ny) || !fixed(nx, ny) {
					continue
				}
				uses := mask&dir.bit != 0
				if uses != (domains[ny*p.Size+nx].only()&dir.opp != 0) {
					return false
				}
				if !uses {
					continue
				}
				a, b := find(y*p.Size+x), find(ny*p.Size+nx)
				if a == b {
					return false
				}
				parent[a] = b
			}
		}
	}
	for y := range p.Size {
		for x := range p.Size {
			if !p.activeAt(x, y) {
				continue
			}
			i := y*p.Size + x
			root := find(i)
			size[root]++
			if open[i] {
				open[root] = true
				continue
			}
			mask := domains[i].only()
			for _, dir := range directions {
				nx, ny := x+dir.dx, y+dir.dy
				if mask&dir.bit != 0 && !fixed(nx, ny) {
					open[root] = true
				}
			}
		}
	}
	for i := range parent {
		if parent[i] == i && size[i] > 0 && !open[i] && size[i] < active {
			return false
		}
	}
	return true
}

func allConnected(p Puzzle, domains []maskSet) bool {
	start := p.firstActive()
	seen := make([]bool, len(domains))
	seen[start.Y*p.Size+start.X] = true
	queue := []point{start}
	reached := 0
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		reached++
		mask := domains[cur.Y*p.Size+cur.X].only()
		for _, dir := range directions {
			nx, ny := cur.X+dir.dx, cur.Y+dir.dy
			if mask&dir.bit == 0 || !p.activeAt(nx, ny) || seen[ny*p.Size+nx] {
				continue
			}
			seen[ny*p.Size+nx] = true
			queue = append(queue, point{X: nx, Y: ny})
		}
	}
	active := 0
	for y := range p.Size {
		for x := range p.Size {
			if p.activeAt(x, y) {
				active++
			}
		}
	}
	return reached == active
}
