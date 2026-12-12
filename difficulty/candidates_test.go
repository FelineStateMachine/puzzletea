package difficulty

import (
	"context"
	"errors"
	"testing"
)

func reportAt(elo Elo, confidence Confidence) Report {
	return Report{ActualElo: elo, Confidence: confidence}
}

func TestSelectBestCandidateKeepsClosest(t *testing.T) {
	elos := []Elo{900, 1210, 1180, 1500}
	built := 0
	got, report, err := SelectBestCandidate(context.Background(), CandidateSearch[int]{
		Target: 1200,
		Count:  len(elos),
		Build: func(i int) (int, Report, error) {
			built++
			return i, reportAt(elos[i], ConfidenceHigh), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != 1 || report.ActualElo != 1210 {
		t.Fatalf("best = candidate %d at %d, want candidate 1 at 1210", got, report.ActualElo)
	}
	if built != len(elos) {
		t.Fatalf("built %d candidates, want %d", built, len(elos))
	}
}

func TestSelectBestCandidateStopsWhenDone(t *testing.T) {
	built := 0
	_, report, err := SelectBestCandidate(context.Background(), CandidateSearch[int]{
		Target: 1200,
		Count:  8,
		Build: func(i int) (int, Report, error) {
			built++
			return i, reportAt(1195, ConfidenceHigh), nil
		},
		Done: func(best Report, _ int) bool { return Within(best, 1200, 10) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if built != 1 || report.ActualElo != 1195 {
		t.Fatalf("built %d candidates (best %d), want 1", built, report.ActualElo)
	}
}

func TestSelectBestCandidateAcceptVetsOnlyWinners(t *testing.T) {
	elos := []Elo{1000, 1190, 1100}
	var vetted []int
	got, _, err := SelectBestCandidate(context.Background(), CandidateSearch[int]{
		Target: 1200,
		Count:  len(elos),
		Build: func(i int) (int, Report, error) {
			return i, reportAt(elos[i], ConfidenceHigh), nil
		},
		Accept: func(i int, _ Report) bool {
			vetted = append(vetted, i)
			return i != 1
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != 2 {
		t.Fatalf("best = candidate %d, want 2 after candidate 1 is rejected", got)
	}
	if len(vetted) != 3 {
		t.Fatalf("vetted %v, want every would-be winner", vetted)
	}
}

func TestSelectBestCandidateErrors(t *testing.T) {
	buildErr := errors.New("no board")
	_, _, err := SelectBestCandidate(context.Background(), CandidateSearch[int]{
		Target: 1200,
		Count:  3,
		Build:  func(int) (int, Report, error) { return 0, Report{}, buildErr },
	})
	if !errors.Is(err, buildErr) {
		t.Fatalf("err = %v, want the last build error", err)
	}

	_, _, err = SelectBestCandidate(context.Background(), CandidateSearch[int]{Target: 1200})
	if !errors.Is(err, ErrNoCandidate) {
		t.Fatalf("err = %v, want ErrNoCandidate", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err = SelectBestCandidate(ctx, CandidateSearch[int]{
		Target: 1200,
		Count:  3,
		Build: func(int) (int, Report, error) {
			t.Fatal("built a candidate after cancellation")
			return 0, Report{}, nil
		},
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestWithinNeedsHighConfidence(t *testing.T) {
	if !Within(reportAt(1210, ConfidenceHigh), 1200, 10) {
		t.Fatal("expected a high-confidence report 10 away to be within 10")
	}
	if Within(reportAt(1200, ConfidenceMedium), 1200, 10) {
		t.Fatal("expected a medium-confidence report not to count")
	}
	if Within(reportAt(1189, ConfidenceHigh), 1200, 10) {
		t.Fatal("expected a report 11 away not to be within 10")
	}
}

func TestNearestBands(t *testing.T) {
	for _, tc := range []struct {
		elo  Elo
		want []int
	}{
		{0, []int{0}},
		{100, []int{0}},
		{500, []int{0, 1}},
		{700, []int{1, 0}},
		{1100, []int{1, 2}},
		{3000, []int{4}},
	} {
		got := NearestBands(tc.elo, 5)
		if len(got) != len(tc.want) || got[0] != tc.want[0] || (len(got) > 1 && got[1] != tc.want[1]) {
			t.Fatalf("NearestBands(%d, 5) = %v, want %v", tc.elo, got, tc.want)
		}
	}
}

func TestAddLogicMetrics(t *testing.T) {
	metrics := Metrics{}
	AddLogicMetrics(metrics, true, 1, []string{"single", "pair"}, []int{3, 2}, []float64{0.5, 2})
	want := Metrics{
		"uses_single":       3,
		"uses_pair":         2,
		"logic_solved":      1,
		"hardest_technique": 1,
		"logic_effort":      5.5,
	}
	if len(metrics) != len(want) {
		t.Fatalf("metrics = %v, want %v", metrics, want)
	}
	for key, value := range want {
		if metrics[key] != value {
			t.Fatalf("%s = %v, want %v", key, metrics[key], value)
		}
	}
}
