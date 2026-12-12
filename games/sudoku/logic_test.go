package sudoku

import (
	"fmt"
	"testing"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

func gridFromString(t *testing.T, s string) grid {
	t.Helper()
	if len(s) != cellCount {
		t.Fatalf("puzzle string has %d cells, want %d", len(s), cellCount)
	}
	var provided []cell
	for i, r := range s {
		if r >= '1' && r <= '9' {
			provided = append(provided, cell{x: i % gridSize, y: i / gridSize, v: int(r - '0')})
		}
	}
	return newGrid(provided)
}

func TestGradeLogicSinglesPuzzle(t *testing.T) {
	g := gridFromString(t, "530070000600195000098000060800060003400803001700020006060000280000419005000080079")
	grade := gradeLogic(&g)
	if !grade.Solved {
		t.Fatalf("singles puzzle not solved: %+v", grade)
	}
	if grade.Hardest > techNakedSingle {
		t.Fatalf("hardest = %s, want a single", techniqueNames[grade.Hardest])
	}
}

func TestGradeLogicStopsOnSearchPuzzle(t *testing.T) {
	// "AI Escargot" needs far more than the implemented techniques.
	g := gridFromString(t, "100007090030020008009600500005300900010080002600004000300000010040000007007000300")
	if grade := gradeLogic(&g); grade.Solved {
		t.Fatalf("search puzzle reported solved by logic: %+v", grade)
	}
}

func TestGradeLogicRejectsConflictingGivens(t *testing.T) {
	g := newGrid([]cell{{x: 0, y: 0, v: 5}, {x: 1, y: 0, v: 5}})
	if grade := gradeLogic(&g); grade.Solved {
		t.Fatal("conflicting givens reported solved")
	}
}

// TestLogicSolverIsSound checks every technique against brute force: whenever
// the technique solver finishes, its grid must be the puzzle's only solution.
func TestLogicSolverIsSound(t *testing.T) {
	seeds := 40
	if testing.Short() {
		seeds = 8
	}
	used := [techCount]int{}
	for _, elo := range []difficulty.Elo{1800, 2400, 3000} {
		givens := providedCountForElo(elo)
		for i := range seeds {
			provided := GenerateProvidedCellsSeeded(givens, difficulty.EloRNG("sudoku", fmt.Sprint("sound", i), elo))
			g := newGrid(provided)
			grade, state := solveLogic(&g, techCount-1)
			if !grade.Solved {
				continue
			}
			for tech, n := range grade.Uses {
				used[tech] += n
			}
			solved := g
			if countSolutions(&solved, 2) != 1 {
				t.Fatalf("elo %d seed %d: logic solved a puzzle without a unique solution", elo, i)
			}
			fillGrid(&solved)
			for c := range cellCount {
				if want := solved[c/gridSize][c%gridSize].v; state.value[c] != want {
					t.Fatalf("elo %d seed %d: cell %d = %d, want %d", elo, i, c, state.value[c], want)
				}
			}
		}
	}
	t.Logf("technique uses: %v", used)
}

func TestGeneratorRespectsTechniqueCeiling(t *testing.T) {
	seeds := 6
	if testing.Short() {
		seeds = 2
	}
	for _, givens := range benchmarkGivens() {
		ceiling := techniqueCeiling(givens)
		if ceiling >= techCount {
			continue
		}
		for i := range seeds {
			provided := GenerateProvidedCellsSeeded(givens, difficulty.EloRNG("sudoku", fmt.Sprint("ceiling", i), 0))
			g := newGrid(provided)
			grade := gradeLogic(&g)
			if !grade.Solved || grade.Hardest > ceiling {
				t.Fatalf("%d givens seed %d: solved=%v hardest=%d, want solved within %s",
					givens, i, grade.Solved, grade.Hardest, techniqueNames[ceiling])
			}
		}
	}
}

func TestForEachCombination(t *testing.T) {
	var got []string
	forEachCombination(4, 2, func(idx []int) bool {
		got = append(got, fmt.Sprint(idx))
		return false
	})
	want := "[[0 1] [0 2] [0 3] [1 2] [1 3] [2 3]]"
	if fmt.Sprint(got) != want {
		t.Fatalf("combinations = %v, want %s", got, want)
	}
}

func openLogicState() logicState {
	var s logicState
	for c := range cellCount {
		s.cand[c] = allDigitsMask
	}
	s.open = cellCount
	return s
}

func digitsMask(digits ...int) uint16 {
	var m uint16
	for _, d := range digits {
		m |= valueBit(d)
	}
	return m
}

func TestNakedTripleEliminates(t *testing.T) {
	s := openLogicState()
	s.cand[0] = digitsMask(1, 2)
	s.cand[1] = digitsMask(2, 3)
	s.cand[2] = digitsMask(1, 3)
	if !s.nakedSubset(3) {
		t.Fatal("naked triple not found")
	}
	if s.cand[5]&digitsMask(1, 2, 3) != 0 {
		t.Fatalf("row cell kept triple digits: %b", s.cand[5])
	}
	if s.cand[0] != digitsMask(1, 2) {
		t.Fatalf("triple cell changed: %b", s.cand[0])
	}
}

func TestHiddenPairEliminates(t *testing.T) {
	s := openLogicState()
	for c := 2; c < gridSize; c++ {
		s.cand[c] &^= digitsMask(4, 7)
	}
	if !s.hiddenSubset(2) {
		t.Fatal("hidden pair not found")
	}
	for _, c := range []int{0, 1} {
		if s.cand[c] != digitsMask(4, 7) {
			t.Fatalf("cell %d = %b, want only 4 and 7", c, s.cand[c])
		}
	}
}

func TestXWingEliminates(t *testing.T) {
	s := openLogicState()
	// Digit 5 sits only in columns 1 and 7 of rows 2 and 6.
	for _, y := range []int{2, 6} {
		for x := range gridSize {
			if x != 1 && x != 7 {
				s.cand[y*gridSize+x] &^= valueBit(5)
			}
		}
	}
	if !s.xWing() {
		t.Fatal("x-wing not found")
	}
	if s.cand[0*gridSize+1]&valueBit(5) != 0 || s.cand[8*gridSize+7]&valueBit(5) != 0 {
		t.Fatal("x-wing kept 5 in covered columns")
	}
	if s.cand[2*gridSize+1]&valueBit(5) == 0 {
		t.Fatal("x-wing removed 5 from its own corner")
	}
}

func TestLockedCandidatesPointing(t *testing.T) {
	s := openLogicState()
	// In box 0, digit 9 only appears in row 0.
	for _, c := range []int{9, 10, 11, 18, 19, 20} {
		s.cand[c] &^= valueBit(9)
	}
	if !s.lockedCandidates() {
		t.Fatal("pointing pair not found")
	}
	if s.cand[5]&valueBit(9) != 0 {
		t.Fatal("pointing kept 9 elsewhere in row 0")
	}
}

func TestSingleOptionsCountsEachFillableCellOnce(t *testing.T) {
	// The classic singles puzzle with its first row filled but for one cell:
	// that cell is both a naked and a hidden single and counts once.
	full := "534678912672195348198342567859761423426853791713924856961537284287419635345286179"
	g := gridFromString(t, "53467891_"+full[9:])
	s, ok := newLogicState(&g)
	if !ok {
		t.Fatal("bad grid")
	}
	if got := s.singleOptions(); got != 1 {
		t.Fatalf("singleOptions = %d, want 1", got)
	}
}

func TestFewerSingleOptionsRateHarder(t *testing.T) {
	base := difficulty.Metrics{"unknown_count": 50, "logic_solved": 1, "hardest_technique": 0}
	easy, hard := difficulty.Metrics{}, difficulty.Metrics{}
	for k, v := range base {
		easy[k], hard[k] = v, v
	}
	easy["single_share"] = 0.6
	hard["single_share"] = 0.1
	if e, h := sudokuActualElo(easy), sudokuActualElo(hard); h <= e {
		t.Fatalf("Elo with few single options = %d, want above %d", h, e)
	}
}
