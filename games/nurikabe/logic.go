package nurikabe

import "slices"

type technique int

const (
	techComplete technique = iota
	techSeparate
	techUnreachable
	techPool
	techIslandExit
	techSeaExit
	techCorner
	techSeaCut
	techContradiction
	techCount
)

var techniqueNames = [techCount]string{
	techComplete:      "complete",
	techSeparate:      "separate",
	techUnreachable:   "unreachable",
	techPool:          "pool",
	techIslandExit:    "island_exit",
	techSeaExit:       "sea_exit",
	techCorner:        "corner",
	techSeaCut:        "sea_cut",
	techContradiction: "contradiction",
}

type logicGrade struct {
	Solved  bool
	Hardest technique
	Uses    [techCount]int
}

func gradeLogic(p Puzzle) logicGrade {
	s := newFlatSolver(p)
	defer s.release()
	grade := logicGrade{Hardest: -1}
	if s.n-s.totalIsland <= 0 {
		return grade
	}
	g := s.buffer(0)
	for i := range g {
		g[i] = unknownCell
		if s.clue[i] > 0 {
			g[i] = islandCell
		}
	}
	trial := make([]cellState, s.n)
	for {
		t, changed, ok := s.logicStep(g)
		if !ok {
			return grade
		}
		if changed == 0 {
			if !slices.Contains(g, unknownCell) {
				grade.Solved = s.isComplete(g)
				return grade
			}
			cell, v := s.findContradiction(g, trial)
			if cell < 0 {
				return grade
			}
			g[cell] = v
			t, changed = techContradiction, 1
		}
		grade.Uses[t] += changed
		grade.Hardest = max(grade.Hardest, t)
	}
}

func (s *flatSolver) logicStep(g []cellState) (technique, int, bool) {
	if !s.computeIslands(g) {
		return 0, 0, false
	}
	seaTarget := s.n - s.totalIsland
	islandCount, seaCount := 0, 0
	for _, v := range g {
		switch v {
		case islandCell:
			islandCount++
		case seaCell:
			seaCount++
		}
	}
	if islandCount > s.totalIsland || seaCount > seaTarget {
		return 0, 0, false
	}
	for t := range techContradiction {
		s.toSea = s.toSea[:0]
		s.toIsland = s.toIsland[:0]
		ok := true
		switch t {
		case techComplete:
			s.surroundComplete(g)
		case techSeparate:
			s.markJoinConflicts(g, nil)
		case techUnreachable:
			ok = s.markUnreachable(g)
		case techPool:
			ok = s.fillPoolCorners(g, nil)
		case techIslandExit:
			ok = s.extendSingleExitIslands(g)
		case techSeaExit:
			ok = s.extendTrappedSea(g, nil, seaCount, seaTarget)
		case techCorner:
			s.markSharedCorners(g)
		case techSeaCut:
			s.markSeaCuts(g, seaCount)
		}
		if !ok {
			return 0, 0, false
		}
		changed := 0
		for _, i := range s.toSea {
			if g[i] == unknownCell {
				g[i] = seaCell
				changed++
			}
		}
		for _, i := range s.toIsland {
			switch g[i] {
			case seaCell:
				return 0, 0, false
			case unknownCell:
				g[i] = islandCell
				changed++
			}
		}
		if changed > 0 {
			return t, changed, true
		}
	}
	return 0, 0, true
}

func (s *flatSolver) surroundComplete(g []cellState) {
	for c := range s.compSize {
		if s.compClueCount[c] == 0 || s.compSize[c] != s.compClue[c] {
			continue
		}
		for _, i := range s.cellsOf(c) {
			for _, q := range s.nbr[i] {
				if q >= 0 && g[q] == unknownCell {
					s.toSea = append(s.toSea, q)
				}
			}
		}
	}
}

func (s *flatSolver) findContradiction(g, trial []cellState) (int, cellState) {
	for i, v := range g {
		if v != unknownCell {
			continue
		}
		for _, guess := range [2]cellState{islandCell, seaCell} {
			copy(trial, g)
			trial[i] = guess
			if !s.propagate(trial, -1) || (!slices.Contains(trial, unknownCell) && !s.isComplete(trial)) {
				if guess == islandCell {
					return i, seaCell
				}
				return i, islandCell
			}
		}
	}
	return -1, unknownCell
}

func (s *flatSolver) markSharedCorners(g []cellState) {
	for c := range s.compSize {
		if s.compClueCount[c] == 0 || s.compClue[c]-s.compSize[c] != 1 {
			continue
		}
		mark := s.nextMark()
		exits := s.queue[:0]
		for _, i := range s.cellsOf(c) {
			for _, q := range s.nbr[i] {
				if q >= 0 && g[q] == unknownCell && s.mark[q] != mark {
					s.mark[q] = mark
					exits = append(exits, q)
				}
			}
		}
		s.queue = exits
		if len(exits) < 2 {
			continue
		}
		for _, q := range s.nbr[exits[0]] {
			if q < 0 || g[q] != unknownCell || s.mark[q] == mark {
				continue
			}
			shared := true
			for _, e := range exits[1:] {
				if !s.adjacent(q, e) {
					shared = false
					break
				}
			}
			if shared {
				s.toSea = append(s.toSea, q)
			}
		}
	}
}

func (s *flatSolver) adjacent(a, b int) bool {
	for _, q := range s.nbr[a] {
		if q == b {
			return true
		}
	}
	return false
}

func (s *flatSolver) markSeaCuts(g []cellState, seaCount int) {
	start := slices.Index(g, seaCell)
	if start < 0 || seaCount < 2 {
		return
	}
	for cut, v := range g {
		if v != unknownCell {
			continue
		}
		mark := s.nextMark()
		s.mark[cut] = mark
		s.mark[start] = mark
		s.queue = append(s.queue[:0], start)
		reached := 1
		for head := 0; head < len(s.queue) && reached < seaCount; head++ {
			for _, q := range s.nbr[s.queue[head]] {
				if q < 0 || s.mark[q] == mark || g[q] == islandCell {
					continue
				}
				s.mark[q] = mark
				if g[q] == seaCell {
					reached++
				}
				s.queue = append(s.queue, q)
			}
		}
		if reached < seaCount {
			s.toSea = append(s.toSea, cut)
		}
	}
}
