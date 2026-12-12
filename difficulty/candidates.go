package difficulty

import (
	"context"
	"errors"
	"math"
)

// CandidateCount is how many puzzles a generator builds for one request
// before keeping the closest to elo. Easy puzzles are cheap but their Elo
// still varies between seeds, so even Elo 0 gets several tries; harder
// targets vary more and get up to 8.
func CandidateCount(elo Elo) int {
	return 4 + int(math.Round(Score01(elo)*4))
}

// AbsElo is the size of an Elo difference.
func AbsElo(delta Elo) Elo {
	return max(delta, -delta)
}

// Gap is how far a report's Elo landed from target.
func Gap(report Report, target Elo) Elo {
	return AbsElo(report.ActualElo - target)
}

// Within reports whether a high-confidence report landed within tolerance of
// target.
func Within(report Report, target, tolerance Elo) bool {
	return report.Confidence == ConfidenceHigh && Gap(report, target) <= tolerance
}

// BetterCandidate reports whether candidate is closer to target than best,
// breaking ties by confidence. Without a best, any candidate is better.
func BetterCandidate(candidate, best Report, target Elo, hasBest bool) bool {
	if !hasBest {
		return true
	}
	candidateGap, bestGap := Gap(candidate, target), Gap(best, target)
	if candidateGap != bestGap {
		return candidateGap < bestGap
	}
	return confidenceRank(candidate.Confidence) > confidenceRank(best.Confidence)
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

// ErrNoCandidate is returned when a candidate search builds no puzzle.
var ErrNoCandidate = errors.New("no candidate puzzle")

// CandidateSearch is a best-of-N search for the puzzle closest to Target.
type CandidateSearch[T any] struct {
	Target Elo
	// Count is the most candidates to build.
	Count int
	// Build makes candidate i. A candidate that fails to build is dropped;
	// if none builds, the search returns the last error.
	Build func(i int) (T, Report, error)
	// Accept, when set, vets a candidate that would become the best. Use it
	// for checks too slow to run on every candidate.
	Accept func(puzzle T, report Report) bool
	// Done, when set, ends the search before candidate next once the best
	// so far is good enough.
	Done func(best Report, next int) bool
}

// SelectBestCandidate runs search and returns the puzzle closest to its
// target. It stops with the context's error once ctx is done.
func SelectBestCandidate[T any](ctx context.Context, search CandidateSearch[T]) (T, Report, error) {
	var (
		best       T
		bestReport Report
		found      bool
		lastErr    error
	)
	for i := range search.Count {
		if err := ctx.Err(); err != nil {
			var zero T
			return zero, Report{}, err
		}
		if found && search.Done != nil && search.Done(bestReport, i) {
			break
		}
		puzzle, report, err := search.Build(i)
		if err != nil {
			lastErr = err
			continue
		}
		if !BetterCandidate(report, bestReport, search.Target, found) {
			continue
		}
		if search.Accept != nil && !search.Accept(puzzle, report) {
			continue
		}
		best, bestReport, found = puzzle, report, true
	}
	if !found {
		if lastErr == nil {
			lastErr = ErrNoCandidate
		}
		return best, Report{}, lastErr
	}
	return best, bestReport, nil
}
