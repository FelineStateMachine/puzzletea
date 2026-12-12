package nurikabe

import (
	"context"
	"errors"
	"slices"
	"sync"
)

var errNodeLimit = errors.New("solver node limit exceeded")

var errAltFound = errors.New("alternate solution found")

type SolveStats struct {
	Nodes    int
	Branches int
	MaxDepth int
}

// CountSolutionsContext counts solutions up to limit, exploring at most
// nodeLimit search nodes. A non-nil error means the count is a lower bound.
func CountSolutionsContext(ctx context.Context, puzzle Puzzle, limit, nodeLimit int) (int, SolveStats, error) {
	count, _, stats, err := solvePuzzle(ctx, puzzle, limit, nodeLimit, nil)
	return count, stats, err
}

func findAlternateSolution(ctx context.Context, puzzle Puzzle, known []cellState, nodeLimit int) ([]cellState, SolveStats, error) {
	count, solutions, stats, err := solvePuzzle(ctx, puzzle, 2, nodeLimit, known)
	if err != nil {
		return nil, stats, err
	}
	for _, s := range solutions[:count] {
		if !equalCells(s, known) {
			return s, stats, nil
		}
	}
	return nil, stats, nil
}

func equalCells(a, b []cellState) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func solvePuzzle(
	ctx context.Context,
	puzzle Puzzle,
	limit, nodeLimit int,
	prefer []cellState,
) (int, [][]cellState, SolveStats, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if limit <= 0 {
		return 0, nil, SolveStats{}, nil
	}
	if nodeLimit <= 0 {
		nodeLimit = 250000
	}
	if err := validateClues(puzzle.Clues, puzzle.Width, puzzle.Height); err != nil {
		return 0, nil, SolveStats{}, err
	}
	if err := ctx.Err(); err != nil {
		return 0, nil, SolveStats{}, err
	}

	s := newFlatSolver(puzzle)
	defer s.release()
	s.ctx = ctx
	s.limit = limit
	s.nodeLimit = nodeLimit
	s.prefer = prefer

	root := s.buffer(0)
	for i := range root {
		root[i] = unknownCell
		if s.clue[i] > 0 {
			root[i] = islandCell
		}
	}
	err := s.dfs(0, -1)
	if errors.Is(err, errAltFound) {
		err = nil
	}
	return s.solutionCount, s.solutions, s.stats, err
}

type flatSolver struct {
	w, h, n     int
	clue        []int
	nbr         [][4]int
	totalIsland int

	ctx       context.Context
	limit     int
	nodeLimit int
	prefer    []cellState
	stats     SolveStats

	solutionCount int
	solutions     [][]cellState

	levels [][]cellState

	comp          []int
	compSize      []int
	compClue      []int
	compClueCount []int
	queue         []int
	dist          []int
	mark          []int
	markGen       int
	reach         []int
	reachGen      int
	exitMark      []int
	regionSeen    []int
	adjComps      [4]int

	compStart []int
	compCells []int

	toSea    []int
	toIsland []int
	dirty    []int
}

// flatSolverPools keep solvers by grid size: generation runs hundreds of
// short searches per puzzle, and fresh scratch slices for each were a third
// of everything it allocated.
var flatSolverPools sync.Map // point{w, h} -> *sync.Pool

func newFlatSolver(p Puzzle) *flatSolver {
	pool, _ := flatSolverPools.LoadOrStore(point{p.Width, p.Height}, &sync.Pool{})
	s, ok := pool.(*sync.Pool).Get().(*flatSolver)
	if !ok {
		s = allocFlatSolver(p.Width, p.Height)
	}
	s.ctx, s.limit, s.nodeLimit, s.prefer = nil, 0, 0, nil
	s.stats = SolveStats{}
	s.solutionCount, s.solutions = 0, nil
	s.totalIsland = 0
	for y := range p.Height {
		for x := range p.Width {
			clue := p.Clues[y][x]
			s.clue[y*p.Width+x] = clue
			s.totalIsland += max(0, clue)
		}
	}
	return s
}

// release returns s to its pool. Nothing may use s, or a buffer from it,
// afterward; solutions are copies and stay valid.
func (s *flatSolver) release() {
	s.ctx, s.prefer, s.solutions = nil, nil, nil
	if pool, ok := flatSolverPools.Load(point{s.w, s.h}); ok {
		pool.(*sync.Pool).Put(s)
	}
}

func allocFlatSolver(w, h int) *flatSolver {
	n := w * h
	s := &flatSolver{
		w:          w,
		h:          h,
		n:          n,
		clue:       make([]int, n),
		nbr:        make([][4]int, n),
		comp:       make([]int, n),
		queue:      make([]int, 0, n),
		dist:       make([]int, n),
		mark:       make([]int, n),
		reach:      make([]int, n),
		exitMark:   make([]int, n),
		regionSeen: make([]int, n),
	}
	for y := range h {
		for x := range w {
			i := y*w + x
			for d, dir := range dirs {
				nx, ny := x+dir.x, y+dir.y
				if nx < 0 || ny < 0 || nx >= w || ny >= h {
					s.nbr[i][d] = -1
					continue
				}
				s.nbr[i][d] = ny*w + nx
			}
		}
	}
	return s
}

func (s *flatSolver) buffer(depth int) []cellState {
	for len(s.levels) <= depth {
		s.levels = append(s.levels, make([]cellState, s.n))
	}
	return s.levels[depth]
}

func (s *flatSolver) nextMark() int {
	s.markGen++
	return s.markGen
}

func (s *flatSolver) stopErr() error {
	if s.stats.Nodes >= s.nodeLimit {
		return errNodeLimit
	}
	if s.stats.Nodes&31 == 0 {
		if err := s.ctx.Err(); err != nil {
			return err
		}
	}
	return nil
}

func (s *flatSolver) dfs(depth, changed int) error {
	if err := s.stopErr(); err != nil {
		return err
	}
	s.stats.Nodes++
	s.stats.MaxDepth = max(s.stats.MaxDepth, depth)

	g := s.levels[depth]
	if !s.propagate(g, changed) {
		return nil
	}

	cell := s.pickBranchCell(g)
	if cell < 0 {
		if s.isComplete(g) {
			s.solutionCount++
			s.solutions = append(s.solutions, append([]cellState(nil), g...))
			if s.prefer != nil && !equalCells(g, s.prefer) {
				return errAltFound
			}
		}
		return nil
	}

	first, second := islandCell, seaCell
	if s.prefer != nil {
		if s.prefer[cell] == islandCell {
			first, second = seaCell, islandCell
		}
	}

	s.stats.Branches++
	next := s.buffer(depth + 1)
	for _, v := range [2]cellState{first, second} {
		copy(next, g)
		next[cell] = v
		if err := s.dfs(depth+1, cell); err != nil {
			return err
		}
		if s.solutionCount >= s.limit {
			return nil
		}
	}
	return nil
}

func (s *flatSolver) computeIslands(g []cellState) bool {
	for i := range s.comp {
		s.comp[i] = -1
	}
	s.compSize = s.compSize[:0]
	s.compClue = s.compClue[:0]
	s.compClueCount = s.compClueCount[:0]
	s.compStart = s.compStart[:0]
	s.compCells = s.compCells[:0]

	for start := range g {
		if g[start] != islandCell || s.comp[start] >= 0 {
			continue
		}
		id := len(s.compSize)
		first := len(s.compCells)
		s.compStart = append(s.compStart, first)
		clue, clueCount := 0, 0
		s.compCells = append(s.compCells, start)
		s.comp[start] = id
		for head := first; head < len(s.compCells); head++ {
			p := s.compCells[head]
			if s.clue[p] > 0 {
				clueCount++
				clue = s.clue[p]
			}
			for _, q := range s.nbr[p] {
				if q >= 0 && g[q] == islandCell && s.comp[q] < 0 {
					s.comp[q] = id
					s.compCells = append(s.compCells, q)
				}
			}
		}
		size := len(s.compCells) - first
		if clueCount > 1 || (clueCount == 1 && size > clue) {
			return false
		}
		s.compSize = append(s.compSize, size)
		s.compClue = append(s.compClue, clue)
		s.compClueCount = append(s.compClueCount, clueCount)
	}
	s.compStart = append(s.compStart, len(s.compCells))
	return true
}

func (s *flatSolver) cellsOf(c int) []int {
	return s.compCells[s.compStart[c]:s.compStart[c+1]]
}

func (s *flatSolver) propagate(g []cellState, changed int) bool {
	seaTarget := s.n - s.totalIsland
	if seaTarget <= 0 {
		return false
	}
	var dirty []int
	if changed >= 0 {
		s.dirty = append(s.dirty[:0], changed)
		dirty = s.dirty
	}
	islandCount, seaCount := 0, 0
	for _, v := range g {
		switch v {
		case islandCell:
			islandCount++
		case seaCell:
			seaCount++
		}
	}
	for {
		if !s.computeIslands(g) {
			return false
		}
		if islandCount > s.totalIsland || seaCount > seaTarget {
			return false
		}

		s.toSea = s.toSea[:0]
		s.toIsland = s.toIsland[:0]
		s.markJoinConflicts(g, dirty)
		if !s.markUnreachable(g) ||
			!s.extendTrappedSea(g, dirty, seaCount, seaTarget) ||
			!s.fillPoolCorners(g, dirty) ||
			!s.extendSingleExitIslands(g) {
			return false
		}
		if len(s.toSea) == 0 && len(s.toIsland) == 0 {
			return true
		}
		s.dirty = s.dirty[:0]
		for _, i := range s.toSea {
			if g[i] == unknownCell {
				seaCount++
			}
			g[i] = seaCell
			s.dirty = append(s.dirty, i)
		}
		for _, i := range s.toIsland {
			switch g[i] {
			case seaCell:
				return false
			case unknownCell:
				islandCount++
			}
			g[i] = islandCell
			s.dirty = append(s.dirty, i)
		}
		dirty = s.dirty
	}
}

func (s *flatSolver) markJoinConflicts(g []cellState, near []int) {
	if near == nil {
		for i, v := range g {
			if v == unknownCell {
				s.joinConflict(g, i)
			}
		}
		return
	}
	mark := s.nextMark()
	for _, d := range near {
		if g[d] != islandCell || s.mark[s.compCells[s.compStart[s.comp[d]]]] == mark {
			continue
		}
		for _, i := range s.cellsOf(s.comp[d]) {
			s.mark[i] = mark
			for _, q := range s.nbr[i] {
				if q >= 0 && g[q] == unknownCell && s.mark[q] != mark {
					s.mark[q] = mark
					s.joinConflict(g, q)
				}
			}
		}
	}
}

func (s *flatSolver) joinConflict(g []cellState, i int) {
	n := 0
	for _, q := range s.nbr[i] {
		if q < 0 || g[q] != islandCell {
			continue
		}
		c := s.comp[q]
		dup := false
		for k := range n {
			if s.adjComps[k] == c {
				dup = true
				break
			}
		}
		if !dup {
			s.adjComps[n] = c
			n++
		}
	}
	if n == 0 {
		return
	}
	clued, clue, size := 0, 0, 1
	for k := range n {
		c := s.adjComps[k]
		size += s.compSize[c]
		if s.compClueCount[c] > 0 {
			clued++
			clue = s.compClue[c]
		}
	}
	if clued > 1 || (clued == 1 && size > clue) {
		s.toSea = append(s.toSea, i)
	}
}

func (s *flatSolver) markUnreachable(g []cellState) bool {
	s.reachGen++
	reachMark := s.reachGen

	for c := range s.compSize {
		if s.compClueCount[c] == 0 {
			continue
		}
		cells := s.cellsOf(c)
		for _, i := range cells {
			s.reach[i] = reachMark
		}
		remaining := s.compClue[c] - s.compSize[c]
		if remaining == 0 {
			continue
		}
		mark := s.nextMark()
		s.queue = s.queue[:0]
		for _, i := range cells {
			s.mark[i] = mark
			s.dist[i] = 0
			s.queue = append(s.queue, i)
		}
		reached := 0
		for head := 0; head < len(s.queue); head++ {
			p := s.queue[head]
			if s.dist[p] >= remaining {
				continue
			}
			for _, q := range s.nbr[p] {
				if q < 0 || s.mark[q] == mark || g[q] == seaCell {
					continue
				}
				s.mark[q] = mark
				if g[q] == islandCell && s.compClueCount[s.comp[q]] > 0 {
					continue
				}
				if s.touchesOtherClue(g, q, c) {
					continue
				}
				s.dist[q] = s.dist[p] + 1
				s.reach[q] = reachMark
				reached++
				s.queue = append(s.queue, q)
			}
		}
		if reached < remaining {
			return false
		}
	}

	for i, v := range g {
		if s.reach[i] == reachMark {
			continue
		}
		switch v {
		case unknownCell:
			s.toSea = append(s.toSea, i)
		case islandCell:
			return false
		}
	}
	return true
}

func (s *flatSolver) touchesOtherClue(g []cellState, cell, comp int) bool {
	for _, q := range s.nbr[cell] {
		if q < 0 || g[q] != islandCell {
			continue
		}
		c := s.comp[q]
		if c != comp && s.compClueCount[c] > 0 {
			return true
		}
	}
	return false
}

func (s *flatSolver) extendTrappedSea(g []cellState, near []int, seaCount, seaTarget int) bool {
	if seaCount == 0 {
		return true
	}
	regionMark := s.nextMark()
	if near == nil {
		for start := range g {
			if !s.checkSeaRegion(g, start, regionMark, seaCount, seaTarget) {
				return false
			}
		}
		return true
	}
	for _, c := range near {
		if !s.checkSeaRegion(g, c, regionMark, seaCount, seaTarget) {
			return false
		}
		for _, q := range s.nbr[c] {
			if !s.checkSeaRegion(g, q, regionMark, seaCount, seaTarget) {
				return false
			}
		}
	}
	return true
}

func (s *flatSolver) checkSeaRegion(g []cellState, start, regionMark, seaCount, seaTarget int) bool {
	if start < 0 || g[start] != seaCell || s.regionSeen[start] == regionMark {
		return true
	}
	exits, exit := s.seaRegionExits(g, start)
	for _, c := range s.queue {
		s.regionSeen[c] = regionMark
	}
	if exits > 1 || (len(s.queue) == seaCount && seaCount == seaTarget) {
		return true
	}
	if exits == 0 {
		return false
	}
	s.toSea = append(s.toSea, exit)
	return true
}

func (s *flatSolver) seaRegionExits(g []cellState, start int) (int, int) {
	visit := s.nextMark()
	s.mark[start] = visit
	s.queue = append(s.queue[:0], start)
	exits, exit := 0, -1
	for head := 0; head < len(s.queue); head++ {
		for _, q := range s.nbr[s.queue[head]] {
			if q < 0 {
				continue
			}
			switch g[q] {
			case seaCell:
				if s.mark[q] != visit {
					s.mark[q] = visit
					s.queue = append(s.queue, q)
				}
			case unknownCell:
				if s.exitMark[q] != visit {
					if exits == 1 {
						return 2, exit
					}
					s.exitMark[q] = visit
					exits, exit = 1, q
				}
			}
		}
	}
	return exits, exit
}

func (s *flatSolver) fillPoolCorners(g []cellState, near []int) bool {
	if near == nil {
		for y := 0; y+1 < s.h; y++ {
			for x := 0; x+1 < s.w; x++ {
				if !s.poolBlock(g, y*s.w+x) {
					return false
				}
			}
		}
		return true
	}
	for _, c := range near {
		cx, cy := c%s.w, c/s.w
		for y := max(cy-1, 0); y <= min(cy, s.h-2); y++ {
			for x := max(cx-1, 0); x <= min(cx, s.w-2); x++ {
				if !s.poolBlock(g, y*s.w+x) {
					return false
				}
			}
		}
	}
	return true
}

func (s *flatSolver) poolBlock(g []cellState, i int) bool {
	sea, unknown, unknownCount := 0, -1, 0
	for _, c := range [4]int{i, i + 1, i + s.w, i + s.w + 1} {
		switch g[c] {
		case seaCell:
			sea++
		case unknownCell:
			unknownCount++
			unknown = c
		}
	}
	if sea == 4 {
		return false
	}
	if sea == 3 && unknownCount == 1 {
		s.toIsland = append(s.toIsland, unknown)
	}
	return true
}

func (s *flatSolver) extendSingleExitIslands(g []cellState) bool {
	for c := range s.compSize {
		if s.compClueCount[c] > 0 && s.compSize[c] == s.compClue[c] {
			continue
		}
		exits, exit := s.exitsOf(g, c)
		switch exits {
		case 0:
			return false
		case 1:
			s.toIsland = append(s.toIsland, exit)
		}
	}
	return true
}

func (s *flatSolver) exitsOf(g []cellState, c int) (int, int) {
	mark := s.nextMark()
	exits, exit := 0, -1
	for _, i := range s.cellsOf(c) {
		for _, q := range s.nbr[i] {
			if q >= 0 && g[q] == unknownCell && s.mark[q] != mark {
				s.mark[q] = mark
				exits++
				if exit < 0 {
					exit = q
				}
			}
		}
	}
	return exits, exit
}

func (s *flatSolver) pickBranchCell(g []cellState) int {
	best, bestExits := -1, 0
	for c := range s.compSize {
		if s.compClueCount[c] == 0 || s.compSize[c] == s.compClue[c] {
			continue
		}
		exits, exit := s.exitsOf(g, c)
		if exit >= 0 && (best < 0 || exits < bestExits) {
			best, bestExits = exit, exits
		}
	}
	if best >= 0 {
		return best
	}
	for i, v := range g {
		if v == unknownCell {
			return i
		}
	}
	return -1
}

func (s *flatSolver) isComplete(g []cellState) bool {
	if !s.computeIslands(g) {
		return false
	}
	for c := range s.compSize {
		if s.compClueCount[c] != 1 || s.compSize[c] != s.compClue[c] {
			return false
		}
	}
	for y := 0; y+1 < s.h; y++ {
		for x := 0; x+1 < s.w; x++ {
			i := y*s.w + x
			if g[i] == seaCell && g[i+1] == seaCell && g[i+s.w] == seaCell && g[i+s.w+1] == seaCell {
				return false
			}
		}
	}
	seaCount, start := 0, -1
	for i, v := range g {
		if v == seaCell {
			seaCount++
			if start < 0 {
				start = i
			}
		}
	}
	if seaCount == 0 {
		return false
	}
	mark := s.nextMark()
	s.queue = append(s.queue[:0], start)
	s.mark[start] = mark
	for head := 0; head < len(s.queue); head++ {
		for _, q := range s.nbr[s.queue[head]] {
			if q >= 0 && s.mark[q] != mark && g[q] == seaCell {
				s.mark[q] = mark
				s.queue = append(s.queue, q)
			}
		}
	}
	return len(s.queue) == seaCount
}

type point struct {
	x, y int
}

type islandComponent struct {
	cells     []point
	clueCount int
	clueValue int
	cluePos   point
}

var dirs = [4]point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

type solverScratch struct {
	cells  []point // islandComponentsWithScratch backing array
	width  int
	height int

	compIdx   [][]int
	seen      [][]int
	seenMark  int
	workQueue []point
}

func newSolverScratch(width, height int) *solverScratch {
	s := &solverScratch{
		width:  width,
		height: height,
	}
	if width <= 0 || height <= 0 {
		return s
	}

	s.compIdx = make([][]int, height)
	s.seen = make([][]int, height)
	for y := range height {
		s.compIdx[y] = make([]int, width)
		s.seen[y] = make([]int, width)
	}
	return s
}

func (s *solverScratch) resetComponentIndex() [][]int {
	for y := range s.height {
		for x := range s.width {
			s.compIdx[y][x] = -1
		}
	}
	return s.compIdx
}

func (s *solverScratch) nextSeenMark() int {
	s.seenMark++
	if s.seenMark > 0 {
		return s.seenMark
	}
	for y := range s.height {
		for x := range s.width {
			s.seen[y][x] = 0
		}
	}
	s.seenMark = 1
	return s.seenMark
}

func isSolvedGrid(g grid, clues clueGrid) bool {
	if len(g) == 0 || len(g[0]) == 0 {
		return false
	}
	scratch := newSolverScratch(len(g[0]), len(g))
	return isSolvedGridWithScratch(g, clues, scratch)
}

func isSolvedGridWithScratch(g grid, clues clueGrid, scratch *solverScratch) bool {
	normalized := normalizeSolvedGrid(g, clues)
	return isNormalizedSolvedGridWithScratch(normalized, clues, scratch)
}

func normalizeSolvedGrid(g grid, clues clueGrid) grid {
	normalized := g.clone()
	for y := range normalized {
		for x := range normalized[y] {
			if clues[y][x] > 0 || normalized[y][x] != seaCell {
				normalized[y][x] = islandCell
			}
		}
	}
	return normalized
}

func isNormalizedSolvedGridWithScratch(g grid, clues clueGrid, scratch *solverScratch) bool {
	if len(g) == 0 || len(g[0]) == 0 {
		return false
	}

	height := len(g)
	width := len(g[0])
	for y := range height {
		for x := range width {
			if clues[y][x] > 0 && g[y][x] != islandCell {
				return false
			}
			if g[y][x] == unknownCell {
				return false
			}
		}
	}

	if hasSeaSquare(g) {
		return false
	}
	if !isSeaConnectedWithScratch(g, scratch) {
		return false
	}

	comps, _ := islandComponentsWithScratch(g, clues, scratch)
	seenClues := 0
	for _, comp := range comps {
		if comp.clueCount != 1 {
			return false
		}
		if len(comp.cells) != comp.clueValue {
			return false
		}
		seenClues++
	}

	return seenClues == countClues(clues)
}

func isSeaConnectedWithScratch(g grid, scratch *solverScratch) bool {
	height := len(g)
	if height == 0 {
		return false
	}
	width := len(g[0])

	start := point{-1, -1}
	seaCount := 0
	for y := range height {
		for x := range width {
			if g[y][x] == seaCell {
				seaCount++
				if start.x == -1 {
					start = point{x, y}
				}
			}
		}
	}
	if seaCount == 0 {
		return false
	}

	seenMark := scratch.nextSeenMark()
	scratch.workQueue = scratch.workQueue[:0]
	scratch.workQueue = append(scratch.workQueue, start)
	scratch.seen[start.y][start.x] = seenMark
	seen := 1

	for len(scratch.workQueue) > 0 {
		p := scratch.workQueue[0]
		scratch.workQueue = scratch.workQueue[1:]
		for _, d := range dirs {
			nx, ny := p.x+d.x, p.y+d.y
			if nx < 0 || ny < 0 || nx >= width || ny >= height {
				continue
			}
			if scratch.seen[ny][nx] == seenMark || g[ny][nx] != seaCell {
				continue
			}
			scratch.seen[ny][nx] = seenMark
			seen++
			scratch.workQueue = append(scratch.workQueue, point{nx, ny})
		}
	}

	return seen == seaCount
}

func hasSeaSquare(g grid) bool {
	height := len(g)
	if height == 0 {
		return false
	}
	width := len(g[0])
	for y := 0; y < height-1; y++ {
		for x := 0; x < width-1; x++ {
			if g[y][x] == seaCell && g[y][x+1] == seaCell && g[y+1][x] == seaCell && g[y+1][x+1] == seaCell {
				return true
			}
		}
	}
	return false
}

func islandComponents(g grid, clues clueGrid) ([]islandComponent, [][]int) {
	if len(g) == 0 || len(g[0]) == 0 {
		return nil, nil
	}
	scratch := newSolverScratch(len(g[0]), len(g))
	return islandComponentsWithScratch(g, clues, scratch)
}

func islandComponentsWithScratch(g grid, clues clueGrid, scratch *solverScratch) ([]islandComponent, [][]int) {
	height := len(g)
	width := len(g[0])
	idx := scratch.resetComponentIndex()

	components := make([]islandComponent, 0)
	// Components share one backing array: each is a contiguous run of it.
	cells := scratch.cells[:0]
	if cap(cells) < width*height {
		cells = make([]point, 0, width*height)
	}
	for y := range height {
		for x := range width {
			if g[y][x] != islandCell || idx[y][x] >= 0 {
				continue
			}

			compIndex := len(components)
			comp := islandComponent{cluePos: point{-1, -1}}
			first := len(cells)
			cells = append(cells, point{x, y})
			idx[y][x] = compIndex

			for head := first; head < len(cells); head++ {
				p := cells[head]
				if clues[p.y][p.x] > 0 {
					comp.clueCount++
					comp.clueValue = clues[p.y][p.x]
					comp.cluePos = p
				}

				for _, d := range dirs {
					nx, ny := p.x+d.x, p.y+d.y
					if nx < 0 || ny < 0 || nx >= width || ny >= height {
						continue
					}
					if g[ny][nx] != islandCell || idx[ny][nx] >= 0 {
						continue
					}
					idx[ny][nx] = compIndex
					cells = append(cells, point{nx, ny})
				}
			}
			comp.cells = cells[first:len(cells):len(cells)]
			components = append(components, comp)
		}
	}
	scratch.cells = cells

	return components, idx
}

func componentCanReachClue(g grid, clues clueGrid, comp islandComponent) bool {
	if len(g) == 0 || len(g[0]) == 0 {
		return false
	}
	scratch := newSolverScratch(len(g[0]), len(g))
	return componentCanReachClueWithScratch(g, clues, comp, scratch)
}

func componentCanReachClueWithScratch(
	g grid,
	clues clueGrid,
	comp islandComponent,
	scratch *solverScratch,
) bool {
	height := len(g)
	width := len(g[0])
	seenMark := scratch.nextSeenMark()
	scratch.workQueue = scratch.workQueue[:0]
	for _, c := range comp.cells {
		scratch.seen[c.y][c.x] = seenMark
		scratch.workQueue = append(scratch.workQueue, c)
	}

	for len(scratch.workQueue) > 0 {
		p := scratch.workQueue[0]
		scratch.workQueue = scratch.workQueue[1:]
		if clues[p.y][p.x] > 0 {
			return true
		}
		for _, d := range dirs {
			nx, ny := p.x+d.x, p.y+d.y
			if nx < 0 || ny < 0 || nx >= width || ny >= height {
				continue
			}
			if scratch.seen[ny][nx] == seenMark || g[ny][nx] == seaCell {
				continue
			}
			scratch.seen[ny][nx] = seenMark
			scratch.workQueue = append(scratch.workQueue, point{nx, ny})
		}
	}

	return false
}

func hasAnyUnknown(g grid) bool {
	for _, row := range g {
		if slices.Contains(row, unknownCell) {
			return true
		}
	}
	return false
}

func computeConflicts(marks grid, clues clueGrid) [][]bool {
	height := len(marks)
	width := len(marks[0])
	conflicts := make([][]bool, height)
	for y := range height {
		conflicts[y] = make([]bool, width)
	}

	for y := 0; y < height-1; y++ {
		for x := 0; x < width-1; x++ {
			if marks[y][x] == seaCell && marks[y][x+1] == seaCell && marks[y+1][x] == seaCell && marks[y+1][x+1] == seaCell {
				conflicts[y][x] = true
				conflicts[y][x+1] = true
				conflicts[y+1][x] = true
				conflicts[y+1][x+1] = true
			}
		}
	}

	comps, _ := islandComponents(marks, clues)
	for _, comp := range comps {
		bad := false
		size := len(comp.cells)
		if comp.clueCount > 1 {
			bad = true
		}
		if comp.clueCount == 1 && size > comp.clueValue {
			bad = true
		}
		if comp.clueCount == 0 && !componentCanReachClue(marks, clues, comp) {
			bad = true
		}
		if !hasAnyUnknown(marks) && comp.clueCount == 1 && size != comp.clueValue {
			bad = true
		}
		if bad {
			for _, c := range comp.cells {
				conflicts[c.y][c.x] = true
			}
		}
	}

	if !hasAnyUnknown(marks) {
		markDisconnectedSeaConflicts(marks, conflicts)
	}

	return conflicts
}

func markDisconnectedSeaConflicts(marks grid, conflicts [][]bool) {
	height := len(marks)
	width := len(marks[0])
	visited := make([][]bool, height)
	for y := range height {
		visited[y] = make([]bool, width)
	}

	var components [][]point
	for y := range height {
		for x := range width {
			if marks[y][x] != seaCell || visited[y][x] {
				continue
			}
			queue := []point{{x, y}}
			visited[y][x] = true
			component := []point{}
			for len(queue) > 0 {
				p := queue[0]
				queue = queue[1:]
				component = append(component, p)
				for _, d := range dirs {
					nx, ny := p.x+d.x, p.y+d.y
					if nx < 0 || ny < 0 || nx >= width || ny >= height {
						continue
					}
					if visited[ny][nx] || marks[ny][nx] != seaCell {
						continue
					}
					visited[ny][nx] = true
					queue = append(queue, point{nx, ny})
				}
			}
			components = append(components, component)
		}
	}

	if len(components) <= 1 {
		return
	}

	largestIdx := 0
	largestSize := len(components[0])
	for i := 1; i < len(components); i++ {
		if len(components[i]) > largestSize {
			largestSize = len(components[i])
			largestIdx = i
		}
	}

	for i, component := range components {
		if i == largestIdx {
			continue
		}
		for _, c := range component {
			conflicts[c.y][c.x] = true
		}
	}
}
