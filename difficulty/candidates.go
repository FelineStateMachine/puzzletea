package difficulty

import "math"

// CandidateCount is how many puzzles a generator builds for one request
// before keeping the closest to elo. Easy puzzles are cheap but their Elo
// still varies between seeds, so even Elo 0 gets several tries; harder
// targets vary more and get up to 8.
func CandidateCount(elo Elo) int {
	return 4 + int(math.Round(Score01(elo)*4))
}

func BetterCandidate(candidate, best Report, target Elo, hasBest bool) bool {
	if !hasBest {
		return true
	}
	candidateDelta := absInt(int(candidate.ActualElo) - int(target))
	bestDelta := absInt(int(best.ActualElo) - int(target))
	if candidateDelta != bestDelta {
		return candidateDelta < bestDelta
	}
	return confidenceRank(candidate.Confidence) > confidenceRank(best.Confidence)
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func confidenceRank(confidence Confidence) int {
	switch confidence {
	case ConfidenceHigh:
		return 3
	case ConfidenceMedium:
		return 2
	case ConfidenceLow:
		return 1
	default:
		return 0
	}
}
