package nonogram

import (
	"context"
	"math/rand/v2"
	"time"
)

func GenerateRandomTomography(mode NonogramMode) Hints {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return GenerateRandomTomographySeeded(mode, rng)
}

func GenerateRandomTomographySeeded(mode NonogramMode, rng *rand.Rand) Hints {
	return GenerateRandomTomographySeededContext(context.Background(), mode, rng)
}

func GenerateRandomTomographySeededContext(ctx context.Context, mode NonogramMode, rng *rand.Rand) Hints {
	maxDim := max(mode.Width, mode.Height)
	timeout := time.Duration(maxDim) * time.Second

	for attempt := range maxAttempts {
		if ctx.Err() != nil {
			return Hints{}
		}
		density := lerp(mode.Density, 0.5, float64(attempt)*0.02)
		s := generateRandomStateSeeded(mode.Height, mode.Width, density, rng)
		g := newGrid(s)
		hints := generateTomography(g)
		if !isValidPuzzle(hints, mode.Height, mode.Width) {
			continue
		}
		attemptCtx, cancel := context.WithTimeout(ctx, timeout)
		count := countSolutions(hints, mode.Width, mode.Height, 2, attemptCtx)
		cancel()
		if count == 1 {
			return hints
		}
	}
	return Hints{}
}

func generateLinePossibilities(length int, hint []int) [][]cellState {
	if len(hint) == 0 || (len(hint) == 1 && hint[0] == 0) {
		result := make([]cellState, length)
		for i := range result {
			result[i] = cellEmpty
		}
		return [][]cellState{result}
	}

	totalFilled := 0
	for _, h := range hint {
		totalFilled += h
	}
	minLength := totalFilled + len(hint) - 1
	if minLength > length {
		return nil
	}

	return generateLinePossibilitiesRecursive(length, hint, 0, 0, make([]cellState, 0, length))
}

func generateLinePossibilitiesRecursive(length int, hint []int, hintIdx, pos int, current []cellState) [][]cellState {
	if hintIdx == len(hint) {
		for len(current) < length {
			current = append(current, cellEmpty)
		}
		return [][]cellState{append([]cellState(nil), current...)}
	}

	blockLen := hint[hintIdx]
	remainingHints := hint[hintIdx+1:]
	remainingFilled := 0
	for _, h := range remainingHints {
		remainingFilled += h
	}
	minRemaining := remainingFilled + len(remainingHints)

	maxStart := length - blockLen - minRemaining

	var results [][]cellState

	for start := pos; start <= maxStart; start++ {
		newCurrent := append([]cellState(nil), current...)

		for i := len(current); i < start; i++ {
			newCurrent = append(newCurrent, cellEmpty)
		}

		for range blockLen {
			newCurrent = append(newCurrent, cellFilled)
		}

		if hintIdx < len(hint)-1 {
			newCurrent = append(newCurrent, cellEmpty)
		}
		results = append(results, generateLinePossibilitiesRecursive(length, hint, hintIdx+1, len(newCurrent), newCurrent)...)
	}

	return results
}
