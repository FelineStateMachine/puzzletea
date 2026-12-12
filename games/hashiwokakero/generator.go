package hashiwokakero

import (
	"errors"
	"math/rand/v2"
	"slices"
)

const maxGenerateAttempts = 200

type islandPair struct {
	id1 int
	id2 int
}

func GeneratePuzzleSeeded(mode HashiMode, rng *rand.Rand) (Puzzle, error) {
	islandCount := mode.MinIslands + rng.IntN(mode.MaxIslands-mode.MinIslands+1)

	var fallback *Puzzle
	for range maxGenerateAttempts {
		p := tryGenerateSeeded(mode.Width, mode.Height, islandCount, rng)
		if p == nil {
			continue
		}
		solutions, proven := countHashiSolutionsBounded(*p, 2)
		if !proven {
			continue
		}
		if solutions == 1 {
			return *p, nil
		}
		fallback = p
	}
	if fallback != nil {
		return *fallback, nil
	}
	return Puzzle{}, errors.New("failed to generate puzzle after maximum attempts")
}

func tryGenerateSeeded(width, height, islandCount int, rng *rand.Rand) *Puzzle {
	islands := placeIslandsSeeded(width, height, islandCount, rng)
	if islands == nil {
		return nil
	}

	p := &Puzzle{
		Width:   width,
		Height:  height,
		Islands: islands,
	}

	pairs := connectableIslandPairs(p)
	if !buildSpanningTreeWithPairsSeeded(p, pairs, rng) {
		return nil
	}

	addExtraBridgesWithPairsSeeded(p, pairs, rng)

	for i := range p.Islands {
		p.Islands[i].Required = p.BridgeCount(p.Islands[i].ID)
	}

	for _, isl := range p.Islands {
		if isl.Required < 1 {
			return nil
		}
	}

	if !repairAmbiguity(p, rng) {
		return nil
	}

	p.Bridges = nil
	p.invalidateCache()

	return p
}

func placeIslandsSeeded(width, height, count int, rng *rand.Rand) []Island {
	if count <= 0 {
		return nil
	}

	type pos struct{ x, y int }
	occupied := make(map[pos]bool)
	islands := make([]Island, 0, count)

	for i := range count {
		placed := false
		for range 200 {
			x := rng.IntN(width)
			y := rng.IntN(height)
			p := pos{x, y}

			if occupied[p] {
				continue
			}

			tooClose := false
			for _, other := range islands {
				dx := abs(x - other.X)
				dy := abs(y - other.Y)
				if dx <= 1 && dy <= 1 && !(dx == 0 || dy == 0) {
					tooClose = true
					break
				}
			}
			if tooClose {
				continue
			}

			occupied[p] = true
			islands = append(islands, Island{ID: i, X: x, Y: y})
			placed = true
			break
		}
		if !placed {
			return nil
		}
	}

	return islands
}

func connectableIslandPairs(p *Puzzle) []islandPair {
	pairs := make([]islandPair, 0, len(p.Islands)*2)
	for i := range len(p.Islands) {
		for j := i + 1; j < len(p.Islands); j++ {
			a := p.Islands[i]
			b := p.Islands[j]

			if a.X != b.X && a.Y != b.Y {
				continue
			}

			if isDirectlyConnectable(p, a, b) {
				pairs = append(pairs, islandPair{id1: a.ID, id2: b.ID})
			}
		}
	}
	return pairs
}

func buildSpanningTreeWithPairsSeeded(p *Puzzle, pairs []islandPair, rng *rand.Rand) bool {
	if len(p.Islands) <= 1 {
		return true
	}
	if len(pairs) == 0 {
		return false
	}

	order := make([]islandPair, len(pairs))
	copy(order, pairs)

	rng.Shuffle(len(order), func(i, j int) {
		order[i], order[j] = order[j], order[i]
	})

	parent := make(map[int]int)
	rank := make(map[int]int)
	for _, isl := range p.Islands {
		parent[isl.ID] = isl.ID
	}

	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	union := func(a, b int) bool {
		ra, rb := find(a), find(b)
		if ra == rb {
			return false
		}
		if rank[ra] < rank[rb] {
			ra, rb = rb, ra
		}
		parent[rb] = ra
		if rank[ra] == rank[rb] {
			rank[ra]++
		}
		return true
	}

	edgesAdded := 0
	for _, pr := range order {
		if find(pr.id1) == find(pr.id2) {
			continue
		}
		if p.WouldCross(pr.id1, pr.id2) {
			continue
		}
		count := 1 + rng.IntN(2)
		p.SetBridge(pr.id1, pr.id2, count)
		union(pr.id1, pr.id2)
		edgesAdded++
		if edgesAdded == len(p.Islands)-1 {
			break
		}
	}

	return p.IsConnected()
}

func addExtraBridgesWithPairsSeeded(p *Puzzle, pairs []islandPair, rng *rand.Rand) {
	eligible := make([]islandPair, 0, len(pairs))
	degrees := make(map[int]int, len(p.Islands))
	for _, bridge := range p.Bridges {
		degrees[bridge.Island1] += bridge.Count
		degrees[bridge.Island2] += bridge.Count
	}

	for _, pr := range pairs {
		existing := p.GetBridge(pr.id1, pr.id2)
		if existing != nil && existing.Count >= 2 {
			continue
		}
		eligible = append(eligible, pr)
	}

	rng.Shuffle(len(eligible), func(i, j int) {
		eligible[i], eligible[j] = eligible[j], eligible[i]
	})

	limit := len(eligible) / 3
	added := 0
	for _, pr := range eligible {
		if added >= limit {
			break
		}

		existing := p.GetBridge(pr.id1, pr.id2)
		if existing != nil && existing.Count >= 2 {
			continue
		}

		if existing == nil && p.WouldCross(pr.id1, pr.id2) {
			continue
		}

		newCount := 1
		if existing != nil {
			newCount = existing.Count + 1
		}

		addAmount := newCount
		if existing != nil {
			addAmount = newCount - existing.Count
		}
		if degrees[pr.id1]+addAmount > 8 || degrees[pr.id2]+addAmount > 8 {
			continue
		}

		p.SetBridge(pr.id1, pr.id2, newCount)
		degrees[pr.id1] += addAmount
		degrees[pr.id2] += addAmount
		added++
	}
}

func isDirectlyConnectable(p *Puzzle, a, b Island) bool {
	if a.X == b.X {
		minY, maxY := a.Y, b.Y
		if minY > maxY {
			minY, maxY = maxY, minY
		}
		for _, isl := range p.Islands {
			if isl.X == a.X && isl.Y > minY && isl.Y < maxY {
				return false
			}
		}
		return true
	}
	if a.Y == b.Y {
		minX, maxX := a.X, b.X
		if minX > maxX {
			minX, maxX = maxX, minX
		}
		for _, isl := range p.Islands {
			if isl.Y == a.Y && isl.X > minX && isl.X < maxX {
				return false
			}
		}
		return true
	}
	return false
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

const maxRepairSteps = 40

// repairAmbiguity reports false when a solver run exceeded its node budget,
// so the caller drops the board rather than spend seconds proving it.
func repairAmbiguity(p *Puzzle, rng *rand.Rand) bool {
	// A repair only changes bridge counts, never where islands sit, so the
	// solver's edges and crossings carry over between steps.
	s := newHashiSolver(*p)
	s.maxNodes = generatorNodeLimit
	intended := make([]int8, len(s.edges))
	for range maxRepairSteps {
		for i, isl := range p.Islands {
			s.required[i] = isl.Required
		}
		clear(intended)
		for e, edge := range s.edges {
			if b := p.GetBridge(p.Islands[edge.a].ID, p.Islands[edge.b].ID); b != nil {
				intended[e] = int8(b.Count)
			}
		}
		sols := s.solutions(2)
		if s.aborted {
			return false
		}
		var other []int8
		for _, sol := range sols {
			if !slices.Equal(sol, intended) {
				other = sol
				break
			}
		}
		if other == nil || !applyRepair(p, s, intended, other, rng) {
			return true
		}
	}
	return true
}

func applyRepair(p *Puzzle, s *hashiSolver, intended, other []int8, rng *rand.Rand) bool {
	var diff []int
	for e := range intended {
		if intended[e] != other[e] {
			diff = append(diff, e)
		}
	}
	rng.Shuffle(len(diff), func(i, j int) { diff[i], diff[j] = diff[j], diff[i] })
	for _, e := range diff {
		a, b := p.Islands[s.edges[e].a], p.Islands[s.edges[e].b]
		for v := range 3 {
			if v == int(intended[e]) || v == int(other[e]) {
				continue
			}
			old := int(intended[e])
			if old == 0 && p.WouldCross(a.ID, b.ID) {
				continue
			}
			p.SetBridge(a.ID, b.ID, v)
			if p.IsConnected() && p.BridgeCount(a.ID) > 0 && p.BridgeCount(b.ID) > 0 {
				for i := range p.Islands {
					p.Islands[i].Required = p.BridgeCount(p.Islands[i].ID)
				}
				return true
			}
			p.SetBridge(a.ID, b.ID, old)
		}
	}
	return false
}
