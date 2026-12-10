package nurikabe

import (
	"context"
	"image/color"
	"math/rand/v2"

	"github.com/FelineStateMachine/puzzletea/game"
)

func CountSolutions(puzzle Puzzle, limit, nodeLimit int) (int, SolveStats, error) {
	return CountSolutionsContext(context.Background(), puzzle, limit, nodeLimit)
}

func GenerateSeeded(mode NurikabeMode, rng *rand.Rand) (Puzzle, error) {
	return GenerateSeededWithContext(context.Background(), mode, rng)
}

func resolveCellVisual(m Model, x, y int) cellVisual {
	return resolveCellVisualWithState(m, buildRenderGridState(m), x, y)
}

func bridgeFill(m Model, bridge game.DynamicGridBridge) color.Color {
	return bridgeFillWithState(m, buildRenderGridState(m), bridge)
}
