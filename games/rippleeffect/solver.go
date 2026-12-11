package rippleeffect

import "context"

type validationResult struct {
	solved    bool
	conflicts [][]bool
}

func validateGridState(state grid, geo *geometry) validationResult {
	conflicts := newConflictGrid(geo.width, geo.height)
	complete := true

	for cageIdx, cells := range geo.cageCells {
		size := geo.cageSizes[cageIdx]
		seen := make(map[int]point, size)
		for _, cell := range cells {
			value := state[cell.y][cell.x]
			if value == 0 {
				complete = false
				continue
			}
			if value < 1 || value > size {
				conflicts[cell.y][cell.x] = true
				continue
			}
			if prior, exists := seen[value]; exists {
				conflicts[cell.y][cell.x] = true
				conflicts[prior.y][prior.x] = true
				continue
			}
			seen[value] = cell
		}
	}

	for y := range geo.height {
		for x := range geo.width {
			value := state[y][x]
			if value == 0 {
				continue
			}
			for step := 1; step < value; step++ {
				if x+step < geo.width && state[y][x+step] == value {
					conflicts[y][x] = true
					conflicts[y][x+step] = true
				}
				if y+step < geo.height && state[y+step][x] == value {
					conflicts[y][x] = true
					conflicts[y+step][x] = true
				}
			}
		}
	}

	return validationResult{
		solved:    complete && !hasConflicts(conflicts),
		conflicts: conflicts,
	}
}

func newConflictGrid(width, height int) [][]bool {
	conflicts := make([][]bool, height)
	for y := range height {
		conflicts[y] = make([]bool, width)
	}
	return conflicts
}

func hasConflicts(conflicts [][]bool) bool {
	for y := range len(conflicts) {
		for x := range len(conflicts[y]) {
			if conflicts[y][x] {
				return true
			}
		}
	}
	return false
}

func countSolutions(geo *geometry, givens grid, limit int) int {
	return countSolutionsContext(context.Background(), geo, givens, limit)
}

func countSolutionsContext(ctx context.Context, geo *geometry, givens grid, limit int) int {
	if limit <= 0 {
		return 0
	}
	s := newLogicSolver(geo)
	st, ok := s.initial(givens)
	if !ok {
		return 0
	}
	return s.count(ctx, st, limit)
}

func valueAllowed(geo *geometry, state grid, cell point, value int) bool {
	if value <= 0 {
		return false
	}

	cageIdx := geo.cageGrid[cell.y][cell.x]
	if value > geo.cageSizes[cageIdx] {
		return false
	}

	for _, other := range geo.cageCells[cageIdx] {
		if other == cell {
			continue
		}
		if state[other.y][other.x] == value {
			return false
		}
	}

	for step := 1; step < value; step++ {
		if cell.x-step >= 0 && state[cell.y][cell.x-step] == value {
			return false
		}
		if cell.x+step < geo.width && state[cell.y][cell.x+step] == value {
			return false
		}
		if cell.y-step >= 0 && state[cell.y-step][cell.x] == value {
			return false
		}
		if cell.y+step < geo.height && state[cell.y+step][cell.x] == value {
			return false
		}
	}

	return true
}
