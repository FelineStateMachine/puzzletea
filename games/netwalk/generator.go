package netwalk

import (
	"errors"
	"math"
	"math/rand/v2"
)

const maxGenerateAttempts = 64

type generateProfile struct {
	ParentDegreeWeights    [5]int
	OrthogonalPackedWeight int
	DiagonalPackedWeight   int
	SpanGrowthWeight       int
	MinSpanRatio           float64
}

var legacyGenerateProfile = generateProfile{
	ParentDegreeWeights: [5]int{16, 16, 8, -2, -4},
}

func GenerateSeededWithDensity(size int, fillRatio float64, profile generateProfile, rng *rand.Rand) (Puzzle, error) {
	return generateSeededWithProfile(size, targetActiveFromFillRatio(size, fillRatio), profile, rng)
}

func generateSeededWithProfile(size, targetActive int, profile generateProfile, rng *rand.Rand) (Puzzle, error) {
	if size <= 1 {
		return Puzzle{}, errors.New("netwalk size must be at least 2")
	}
	if targetActive < 2 {
		targetActive = 2
	}
	if targetActive > size*size {
		targetActive = size * size
	}

	for attempt := 0; attempt < maxGenerateAttempts; attempt++ {
		puzzle := buildTreePuzzle(size, targetActive, profile, rng)
		scramblePuzzle(&puzzle, rng)
		if !analyzePuzzle(puzzle).solved && countSolutions(puzzle, 2) == 1 {
			return puzzle, nil
		}
	}

	return Puzzle{}, errors.New("failed to generate netwalk puzzle")
}

type frontierEdge struct {
	from point
	to   point
}

type activeBounds struct {
	minX int
	maxX int
	minY int
	maxY int
}

type treeGrid struct {
	size   int
	active []bool
	adj    []directionMask
	bounds activeBounds
	count  int
}

func newTreeGrid(size int) *treeGrid {
	return &treeGrid{
		size:   size,
		active: make([]bool, size*size),
		adj:    make([]directionMask, size*size),
		bounds: activeBounds{minX: size, maxX: -1, minY: size, maxY: -1},
	}
}

func (g *treeGrid) isActive(p point) bool {
	return inBounds(g.size, p) && g.active[p.Y*g.size+p.X]
}

func (g *treeGrid) degree(p point) int {
	return degree(g.adj[p.Y*g.size+p.X])
}

func (g *treeGrid) add(p point) {
	g.active[p.Y*g.size+p.X] = true
	g.count++
	g.bounds.minX = min(g.bounds.minX, p.X)
	g.bounds.maxX = max(g.bounds.maxX, p.X)
	g.bounds.minY = min(g.bounds.minY, p.Y)
	g.bounds.maxY = max(g.bounds.maxY, p.Y)
}

func (g *treeGrid) link(from, to point) {
	dir := directionBetween(from, to)
	g.adj[from.Y*g.size+from.X] |= dir
	g.adj[to.Y*g.size+to.X] |= opposite(dir)
}

func buildTreePuzzle(size, targetActive int, profile generateProfile, rng *rand.Rand) Puzzle {
	puzzle := newPuzzle(size)
	root := point{X: size / 2, Y: size / 2}
	puzzle.Root = root

	grid := newTreeGrid(size)
	grid.add(root)

	frontier := make([]frontierEdge, 0, size*size*2)
	weights := make([]int, 0, size*size*2)
	for grid.count < targetActive {
		frontier = collectFrontier(grid, frontier[:0])
		if len(frontier) == 0 {
			break
		}

		edge := frontier[weightedFrontierIndex(grid, frontier, &weights, profile, rng)]
		grid.add(edge.to)
		grid.link(edge.from, edge.to)
	}

	for y := range size {
		for x := range size {
			if !grid.active[y*size+x] {
				continue
			}
			kind := nodeCell
			if (point{X: x, Y: y}) == root {
				kind = serverCell
			}
			puzzle.Tiles[y][x] = tile{
				BaseMask: grid.adj[y*size+x],
				Kind:     kind,
			}
		}
	}

	return puzzle
}

func collectFrontier(grid *treeGrid, frontier []frontierEdge) []frontierEdge {
	for y := range grid.size {
		for x := range grid.size {
			if !grid.active[y*grid.size+x] {
				continue
			}
			cell := point{X: x, Y: y}
			for _, dir := range directions {
				next := point{X: x + dir.dx, Y: y + dir.dy}
				if !inBounds(grid.size, next) || grid.active[next.Y*grid.size+next.X] {
					continue
				}
				frontier = append(frontier, frontierEdge{from: cell, to: next})
			}
		}
	}
	return frontier
}

func targetActiveFromFillRatio(size int, fillRatio float64) int {
	if size <= 1 {
		return 2
	}
	target := int(math.Round(float64(size*size) * fillRatio))
	if target < 2 {
		return 2
	}
	if target > size*size {
		return size * size
	}
	return target
}

func (b activeBounds) spanX() int {
	return b.maxX - b.minX + 1
}

func (b activeBounds) spanY() int {
	return b.maxY - b.minY + 1
}

func weightedFrontierIndex(
	grid *treeGrid,
	frontier []frontierEdge,
	weights *[]int,
	profile generateProfile,
	rng *rand.Rand,
) int {
	if len(frontier) == 1 {
		return 0
	}

	*weights = (*weights)[:0]
	total := 0
	for _, edge := range frontier {
		weight := frontierWeight(grid, edge, profile)
		*weights = append(*weights, weight)
		total += weight
	}

	pick := rng.IntN(total)
	running := 0
	for i, weight := range *weights {
		running += weight
		if pick < running {
			return i
		}
	}
	return len(frontier) - 1
}

func frontierWeight(grid *treeGrid, edge frontierEdge, profile generateProfile) int {
	deg := min(grid.degree(edge.from), len(profile.ParentDegreeWeights)-1)

	weight := 64 + profile.ParentDegreeWeights[deg]
	orthogonal, diagonal := packedNeighborCounts(grid, edge)
	weight += orthogonal * profile.OrthogonalPackedWeight
	weight += diagonal * profile.DiagonalPackedWeight
	weight += spanGrowthScore(grid.size, edge.to, grid.bounds, profile)
	if weight < 1 {
		return 1
	}
	return weight
}

func packedNeighborCounts(grid *treeGrid, edge frontierEdge) (int, int) {
	orthogonal := 0
	diagonal := 0
	for _, dir := range directions {
		next := point{X: edge.to.X + dir.dx, Y: edge.to.Y + dir.dy}
		if next != edge.from && grid.isActive(next) {
			orthogonal++
		}
	}

	for _, delta := range [4][2]int{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		if grid.isActive(point{X: edge.to.X + delta[0], Y: edge.to.Y + delta[1]}) {
			diagonal++
		}
	}
	return orthogonal, diagonal
}

func spanGrowthScore(size int, candidate point, bounds activeBounds, profile generateProfile) int {
	target := minSpanTarget(size, profile.MinSpanRatio)
	if target == 0 || profile.SpanGrowthWeight == 0 {
		return 0
	}

	score := 0
	if bounds.spanX() < target && (candidate.X < bounds.minX || candidate.X > bounds.maxX) {
		score += profile.SpanGrowthWeight
	}
	if bounds.spanY() < target && (candidate.Y < bounds.minY || candidate.Y > bounds.maxY) {
		score += profile.SpanGrowthWeight
	}
	return score
}

func minSpanTarget(size int, ratio float64) int {
	if size <= 0 || ratio <= 0 {
		return 0
	}
	target := int(math.Ceil(float64(size) * ratio))
	if target < 1 {
		return 1
	}
	if target > size {
		return size
	}
	return target
}

func inBounds(size int, p point) bool {
	return p.X >= 0 && p.X < size && p.Y >= 0 && p.Y < size
}

func scramblePuzzle(puzzle *Puzzle, rng *rand.Rand) {
	if puzzle == nil {
		return
	}

	changed := 0
	nonEmpty := 0
	for y := range puzzle.Size {
		for x := range puzzle.Size {
			t := &puzzle.Tiles[y][x]
			if !isActive(*t) {
				continue
			}
			nonEmpty++
			options := uniqueRotations(t.BaseMask)
			rotation := options[rng.IntN(len(options))]
			t.Rotation = rotation
			t.InitialRotation = rotation
			if rotation != 0 {
				changed++
			}
		}
	}

	if changed > 0 || nonEmpty == 0 {
		return
	}

	active := make([]point, 0, nonEmpty)
	for y := range puzzle.Size {
		for x := range puzzle.Size {
			if isActive(puzzle.Tiles[y][x]) {
				active = append(active, point{X: x, Y: y})
			}
		}
	}
	for _, p := range active {
		t := &puzzle.Tiles[p.Y][p.X]
		options := uniqueRotations(t.BaseMask)
		if len(options) <= 1 {
			continue
		}
		t.Rotation = options[1%len(options)]
		t.InitialRotation = t.Rotation
		return
	}
}

func directionBetween(from, to point) directionMask {
	switch {
	case to.X == from.X && to.Y == from.Y-1:
		return north
	case to.X == from.X+1 && to.Y == from.Y:
		return east
	case to.X == from.X && to.Y == from.Y+1:
		return south
	case to.X == from.X-1 && to.Y == from.Y:
		return west
	default:
		return 0
	}
}

func opposite(mask directionMask) directionMask {
	switch mask {
	case north:
		return south
	case east:
		return west
	case south:
		return north
	case west:
		return east
	default:
		return 0
	}
}
