package hitori

func propagateRequiredMarks(numbers grid, userMarks [][]cellMark, size int) [][]cellMark {
	marks := cloneMarks(userMarks)
	forceWhiteNeighborsFromDrivers(marks, userMarks, size)
	forceDuplicateGroupsInRows(numbers, marks, userMarks, size)
	forceDuplicateGroupsInCols(numbers, marks, userMarks, size)
	return marks
}

func forceWhiteNeighborsFromDrivers(marks, drivers [][]cellMark, size int) {
	dirs := [4]cellPos{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

	for y := range size {
		for x := range size {
			if drivers[y][x] != shaded {
				continue
			}

			for _, d := range dirs {
				nx, ny := x+d.x, y+d.y
				if nx < 0 || nx >= size || ny < 0 || ny >= size {
					continue
				}
				if marks[ny][nx] != unmarked {
					continue
				}
				marks[ny][nx] = circled
			}
		}
	}
}

func forceDuplicateGroupsInRows(numbers grid, marks, drivers [][]cellMark, size int) {
	for y := range size {
		seen := map[rune][]cellPos{}
		for x := range size {
			num := numbers[y][x]
			seen[num] = append(seen[num], cellPos{x, y})
		}
		for _, positions := range seen {
			forceDuplicateGroup(marks, drivers, positions)
		}
	}
}

func forceDuplicateGroupsInCols(numbers grid, marks, drivers [][]cellMark, size int) {
	for x := range size {
		seen := map[rune][]cellPos{}
		for y := range size {
			num := numbers[y][x]
			seen[num] = append(seen[num], cellPos{x, y})
		}
		for _, positions := range seen {
			forceDuplicateGroup(marks, drivers, positions)
		}
	}
}

func forceDuplicateGroup(marks, drivers [][]cellMark, positions []cellPos) {
	if len(positions) <= 1 {
		return
	}

	anyCircled := false
	nonShadedCount := 0
	survivor := cellPos{-1, -1}

	for _, p := range positions {
		switch drivers[p.y][p.x] {
		case circled:
			anyCircled = true
			nonShadedCount++
			survivor = p
		case unmarked:
			nonShadedCount++
			survivor = p
		}
	}

	if anyCircled {
		for _, p := range positions {
			if marks[p.y][p.x] != unmarked {
				continue
			}
			marks[p.y][p.x] = shaded
		}
	}

	if nonShadedCount == 1 && survivor.x >= 0 && marks[survivor.y][survivor.x] == unmarked {
		marks[survivor.y][survivor.x] = circled
	}
}

func hasNoDuplicatesInRows(numbers grid, marks [][]cellMark, size int) bool {
	for y := range size {
		seen := map[rune]bool{}
		for x := range size {
			if marks[y][x] == shaded {
				continue
			}
			num := numbers[y][x]
			if seen[num] {
				return false
			}
			seen[num] = true
		}
	}
	return true
}

func hasNoDuplicatesInCols(numbers grid, marks [][]cellMark, size int) bool {
	for x := range size {
		seen := map[rune]bool{}
		for y := range size {
			if marks[y][x] == shaded {
				continue
			}
			num := numbers[y][x]
			if seen[num] {
				return false
			}
			seen[num] = true
		}
	}
	return true
}

func hasNoAdjacentShaded(marks [][]cellMark, size int) bool {
	for y := range size {
		for x := range size {
			if marks[y][x] != shaded {
				continue
			}
			if x > 0 && marks[y][x-1] == shaded {
				return false
			}
			if x < size-1 && marks[y][x+1] == shaded {
				return false
			}
			if y > 0 && marks[y-1][x] == shaded {
				return false
			}
			if y < size-1 && marks[y+1][x] == shaded {
				return false
			}
		}
	}
	return true
}

func allWhiteConnected(marks [][]cellMark, size int) bool {
	startX, startY := -1, -1
	whiteCount := 0
	for y := range size {
		for x := range size {
			if marks[y][x] != shaded {
				whiteCount++
				if startX == -1 {
					startX, startY = x, y
				}
			}
		}
	}

	if whiteCount <= 1 {
		return true
	}

	type pos struct{ x, y int }
	visited := make([][]bool, size)
	for y := range size {
		visited[y] = make([]bool, size)
	}

	queue := []pos{{startX, startY}}
	visited[startY][startX] = true
	visitedCount := 1

	dirs := [4]pos{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, d := range dirs {
			nx, ny := curr.x+d.x, curr.y+d.y
			if nx >= 0 && nx < size && ny >= 0 && ny < size &&
				!visited[ny][nx] && marks[ny][nx] != shaded {
				visited[ny][nx] = true
				visitedCount++
				queue = append(queue, pos{nx, ny})
			}
		}
	}

	return visitedCount == whiteCount
}

func isValidSolution(numbers grid, marks [][]cellMark, size int) bool {
	return hasNoDuplicatesInRows(numbers, marks, size) &&
		hasNoDuplicatesInCols(numbers, marks, size) &&
		hasNoAdjacentShaded(marks, size) &&
		allWhiteConnected(marks, size)
}

func computeConflicts(numbers grid, marks [][]cellMark, size int) [][]bool {
	conflicts := make([][]bool, size)
	for y := range size {
		conflicts[y] = make([]bool, size)
	}

	markDuplicateConflicts(numbers, marks, conflicts, size)
	markAdjacentShadedConflicts(marks, conflicts, size)
	markDisconnectedWhiteConflicts(marks, conflicts, size)

	return conflicts
}

func markDuplicateConflicts(numbers grid, marks [][]cellMark, conflicts [][]bool, size int) {
	for y := range size {
		seen := map[rune][]int{}
		for x := range size {
			if marks[y][x] == shaded {
				continue
			}
			num := numbers[y][x]
			seen[num] = append(seen[num], x)
		}
		for _, positions := range seen {
			if len(positions) <= 1 {
				continue
			}
			anyCircled := false
			for _, x := range positions {
				if marks[y][x] == circled {
					anyCircled = true
					break
				}
			}
			if anyCircled {
				for _, x := range positions {
					conflicts[y][x] = true
				}
			}
		}
	}

	for x := range size {
		seen := map[rune][]int{}
		for y := range size {
			if marks[y][x] == shaded {
				continue
			}
			num := numbers[y][x]
			seen[num] = append(seen[num], y)
		}
		for _, positions := range seen {
			if len(positions) <= 1 {
				continue
			}
			anyCircled := false
			for _, y := range positions {
				if marks[y][x] == circled {
					anyCircled = true
					break
				}
			}
			if anyCircled {
				for _, y := range positions {
					conflicts[y][x] = true
				}
			}
		}
	}
}

func markAdjacentShadedConflicts(marks [][]cellMark, conflicts [][]bool, size int) {
	for y := range size {
		for x := range size {
			if marks[y][x] != shaded {
				continue
			}
			if x > 0 && marks[y][x-1] == shaded {
				conflicts[y][x] = true
				conflicts[y][x-1] = true
			}
			if y > 0 && marks[y-1][x] == shaded {
				conflicts[y][x] = true
				conflicts[y-1][x] = true
			}
		}
	}
}

func markDisconnectedWhiteConflicts(marks [][]cellMark, conflicts [][]bool, size int) {
	type pos struct{ x, y int }
	visited := make([][]bool, size)
	for y := range size {
		visited[y] = make([]bool, size)
	}

	dirs := [4]pos{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	var components [][]pos

	for sy := range size {
		for sx := range size {
			if marks[sy][sx] == shaded || visited[sy][sx] {
				continue
			}
			var component []pos
			queue := []pos{{sx, sy}}
			visited[sy][sx] = true
			for len(queue) > 0 {
				curr := queue[0]
				queue = queue[1:]
				component = append(component, curr)
				for _, d := range dirs {
					nx, ny := curr.x+d.x, curr.y+d.y
					if nx >= 0 && nx < size && ny >= 0 && ny < size &&
						!visited[ny][nx] && marks[ny][nx] != shaded {
						visited[ny][nx] = true
						queue = append(queue, pos{nx, ny})
					}
				}
			}
			components = append(components, component)
		}
	}

	if len(components) <= 1 {
		return
	}

	largest := 0
	for i, comp := range components {
		if len(comp) > len(components[largest]) {
			largest = i
		}
	}

	for i, comp := range components {
		if i == largest {
			continue
		}
		for _, p := range comp {
			conflicts[p.y][p.x] = true
		}
	}
}
