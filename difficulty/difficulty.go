// Package difficulty defines PuzzleTea's shared Elo difficulty contract.
package difficulty

import "fmt"

type Elo int

const (
	MinElo     Elo = 0
	SoftCapElo Elo = 3000
)

type Confidence string

const (
	ConfidenceLow    Confidence = "low"
	ConfidenceMedium Confidence = "medium"
	ConfidenceHigh   Confidence = "high"
)

type Metrics map[string]float64

type Report struct {
	TargetElo  Elo
	ActualElo  Elo
	Confidence Confidence
	Metrics    Metrics
}

func ValidateElo(elo Elo) error {
	if elo < MinElo || elo > SoftCapElo {
		return fmt.Errorf("difficulty elo %d outside supported range %d..%d", elo, MinElo, SoftCapElo)
	}
	return nil
}

func ClampElo(elo Elo) Elo {
	if elo < MinElo {
		return MinElo
	}
	if elo > SoftCapElo {
		return SoftCapElo
	}
	return elo
}

func Score01(elo Elo) float64 {
	elo = ClampElo(elo)
	return float64(elo-MinElo) / float64(SoftCapElo-MinElo)
}

// Band maps elo onto one of n equal-width bands across MinElo..SoftCapElo.
// Generators use it to pick a parameter row (board size, density) before
// tuning that row to the exact target.
func Band(elo Elo, n int) int {
	if n <= 1 {
		return 0
	}
	band := int(ClampElo(elo)) * n / (int(SoftCapElo) + 1)
	return min(max(band, 0), n-1)
}

// NearestBands is elo's band followed by the neighboring band on the side
// elo leans toward, when there is one. Generators that try two parameter rows
// use it to cover targets near a band edge.
func NearestBands(elo Elo, n int) []int {
	band := Band(elo, n)
	neighbor := band - 1
	if Score01(elo)*float64(n)-float64(band) >= 0.5 {
		neighbor = band + 1
	}
	if neighbor < 0 || neighbor >= n {
		return []int{band}
	}
	return []int{band, neighbor}
}
