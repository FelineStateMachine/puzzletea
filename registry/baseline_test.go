package registry

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
)

// TestEloBaseline prints the backlog's baseline table: for every game,
// targets 0 to 3000 in steps of 250 with PUZZLETEA_BASELINE seeds each.
// PUZZLETEA_BASELINE_GAMES limits it to a comma-separated list of names.
//
//	PUZZLETEA_BASELINE=30 go test ./registry -run TestEloBaseline -v -timeout 0
func TestEloBaseline(t *testing.T) {
	seeds, _ := strconv.Atoi(os.Getenv("PUZZLETEA_BASELINE"))
	if seeds <= 0 {
		t.Skip("set PUZZLETEA_BASELINE to the number of seeds per target")
	}
	only := map[string]bool{}
	for _, name := range strings.Split(os.Getenv("PUZZLETEA_BASELINE_GAMES"), ",") {
		if name = strings.TrimSpace(strings.ToLower(name)); name != "" {
			only[name] = true
		}
	}

	fmt.Printf("Targets 0 to 3000 in steps of 250, %d seeds each.\n\n", seeds)
	fmt.Println("| Game | mean Elo error | Elo 0 error | worst target (error) | unique | mean time | slowest target (time) |")
	fmt.Println("|---|---|---|---|---|---|---|")
	for _, entry := range Entries() {
		name := entry.Definition.Name
		if len(only) > 0 && !only[strings.ToLower(name)] {
			continue
		}
		for _, variant := range entry.Variants {
			fmt.Println(baselineRow(t, name, variant.Elo, seeds))
		}
	}
}

func baselineRow(t *testing.T, name string, spawner game.EloSpawner, seeds int) string {
	var (
		totalErr, totalTime float64
		zeroErr             float64
		worstTarget         difficulty.Elo
		worstErr            float64
		slowTarget          difficulty.Elo
		slowTime            float64
		unique, rated, n    int
	)
	for target := difficulty.Elo(0); target <= difficulty.SoftCapElo; target += 250 {
		targetErr, targetTime := 0.0, 0.0
		for seed := range seeds {
			start := time.Now()
			_, report, err := spawner.SpawnElo(fmt.Sprintf("baseline-%d", seed), target)
			elapsed := time.Since(start).Seconds()
			if err != nil {
				t.Fatalf("%s at Elo %d seed %d: %v", name, target, seed, err)
			}
			e := math.Abs(float64(report.ActualElo - target))
			targetErr += e
			targetTime += elapsed
			if count, ok := report.Metrics["solution_count"]; ok {
				rated++
				if count == 1 {
					unique++
				}
			}
			n++
		}
		targetErr /= float64(seeds)
		targetTime /= float64(seeds)
		totalErr += targetErr
		totalTime += targetTime
		if target == 0 {
			zeroErr = targetErr
		}
		if targetErr > worstErr {
			worstTarget, worstErr = target, targetErr
		}
		if targetTime > slowTime {
			slowTarget, slowTime = target, targetTime
		}
	}
	targets := float64(n / seeds)
	uniqueText := "n/a"
	if rated > 0 {
		uniqueText = fmt.Sprintf("%d/%d", unique, rated)
	}
	return fmt.Sprintf("| %s | %.0f | %.0f | %d (%.0f) | %s | %s | %d (%s) |",
		name, totalErr/targets, zeroErr, worstTarget, worstErr, uniqueText,
		formatSeconds(totalTime/targets), slowTarget, formatSeconds(slowTime))
}

func formatSeconds(s float64) string {
	switch {
	case s >= 1:
		return fmt.Sprintf("%.2fs", s)
	case s >= 0.01:
		return fmt.Sprintf("%.0fms", s*1000)
	case s >= 0.001:
		return fmt.Sprintf("%.1fms", s*1000)
	default:
		return fmt.Sprintf("%.0fµs", s*1e6)
	}
}
