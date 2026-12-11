package netwalk

func countSolutions(p Puzzle, limit int) int {
	if limit <= 0 {
		return 0
	}
	return countSolutionsFrom(p, initialDomains(p), newDomainGrid(p.Size), limit)
}

func countSolutionsFrom(p Puzzle, domains, previous [][][]directionMask, limit int) int {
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

	bestX, bestY, bestLen := -1, -1, 5
	for y := range p.Size {
		for x := range p.Size {
			if !p.activeAt(x, y) {
				continue
			}
			n := len(domains[y][x])
			if n == 0 {
				return 0
			}
			if n > 1 && n < bestLen {
				bestX, bestY, bestLen = x, y, n
			}
		}
	}
	if bestX < 0 {
		if allConnected(p, domains) {
			return 1
		}
		return 0
	}

	count := 0
	for _, mask := range domains[bestY][bestX] {
		branch := cloneDomains(domains)
		branch[bestY][bestX] = []directionMask{mask}
		count += countSolutionsFrom(p, branch, previous, limit-count)
		if count >= limit {
			return count
		}
	}
	return count
}

func fixedTilesConsistent(p Puzzle, domains [][][]directionMask) bool {
	parent := make([]int, p.Size*p.Size)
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
	size := make([]int, len(parent))
	open := make([]bool, len(parent))
	active := 0
	for y := range p.Size {
		for x := range p.Size {
			if !p.activeAt(x, y) {
				continue
			}
			active++
			if len(domains[y][x]) != 1 {
				open[y*p.Size+x] = true
			}
		}
	}
	for y := range p.Size {
		for x := range p.Size {
			if len(domains[y][x]) != 1 {
				continue
			}
			mask := domains[y][x][0]
			for _, dir := range directions[1:3] {
				nx, ny := x+dir.dx, y+dir.dy
				if !p.activeAt(nx, ny) || len(domains[ny][nx]) != 1 {
					continue
				}
				uses := mask&dir.bit != 0
				if uses != (domains[ny][nx][0]&dir.opp != 0) {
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
			mask := domains[y][x][0]
			for _, dir := range directions {
				nx, ny := x+dir.dx, y+dir.dy
				if mask&dir.bit != 0 && len(domains[ny][nx]) != 1 {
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

func allConnected(p Puzzle, domains [][][]directionMask) bool {
	start := p.firstActive()
	seen := make([][]bool, p.Size)
	for y := range seen {
		seen[y] = make([]bool, p.Size)
	}
	seen[start.Y][start.X] = true
	queue := []point{start}
	reached := 0
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		reached++
		mask := domains[cur.Y][cur.X][0]
		for _, dir := range directions {
			nx, ny := cur.X+dir.dx, cur.Y+dir.dy
			if mask&dir.bit == 0 || !p.activeAt(nx, ny) || seen[ny][nx] {
				continue
			}
			seen[ny][nx] = true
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

func cloneDomains(domains [][][]directionMask) [][][]directionMask {
	clone := make([][][]directionMask, len(domains))
	for y := range domains {
		clone[y] = make([][]directionMask, len(domains[y]))
		for x := range domains[y] {
			clone[y][x] = append([]directionMask(nil), domains[y][x]...)
		}
	}
	return clone
}
