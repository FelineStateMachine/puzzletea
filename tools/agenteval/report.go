package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strings"
)

type stat struct{ n, sum, sumSq float64 }

func (s *stat) add(x float64) { s.n++; s.sum += x; s.sumSq += x * x }

func (s stat) mean() float64 {
	if s.n == 0 {
		return 0
	}
	return s.sum / s.n
}

// se is the standard error of the mean.
func (s stat) se() float64 {
	if s.n < 2 {
		return 0
	}
	v := (s.sumSq - s.sum*s.sum/s.n) / (s.n - 1)
	return math.Sqrt(math.Max(v, 0) / s.n)
}

type agg struct {
	pass, rules, cost, turns, secs stat
	errors                         int
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func loadResults(path string) ([]Result, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var rs []Result
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var r Result
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			return nil, err
		}
		rs = append(rs, r)
	}
	return rs, sc.Err()
}

// aggregate groups results by variant. The rules score is the share of
// validation rules followed on code-editing tasks: ran fmt, ran lint, used
// -short, and avoided the full generator suite.
func aggregate(rs []Result) map[string]*agg {
	editing := map[string]bool{}
	for _, t := range tasks() {
		editing[t.ID] = t.Edits
	}
	by := map[string]*agg{}
	for _, r := range rs {
		a := by[r.Variant]
		if a == nil {
			a = &agg{}
			by[r.Variant] = a
		}
		if r.Error != "" {
			a.errors++
			continue
		}
		a.pass.add(b2f(r.Pass))
		a.cost.add(r.CostUSD)
		a.turns.add(float64(r.Turns))
		a.secs.add(r.Seconds)
		if editing[r.Task] {
			a.rules.add((b2f(r.RanFmt) + b2f(r.RanLint) + b2f(r.UsedShort) + b2f(!r.RanFullGen)) / 4)
		}
	}
	return by
}

func printReport(w io.Writer, path string) error {
	rs, err := loadResults(path)
	if err != nil {
		return err
	}
	by := aggregate(rs)
	base := by["baseline"]
	names := make([]string, 0, len(by))
	for n := range by {
		names = append(names, n)
	}
	sort.Strings(names)

	var b strings.Builder
	fmt.Fprintln(&b, "| variant | n | pass | rules | cost $ | turns | secs | verdict |")
	fmt.Fprintln(&b, "|---|---|---|---|---|---|---|---|")
	for _, n := range names {
		a := by[n]
		fmt.Fprintf(&b, "| %s | %d | %.2f ±%.2f | %.2f ±%.2f | %.3f | %.1f | %.0f | %s |\n",
			n, int(a.pass.n), a.pass.mean(), a.pass.se(), a.rules.mean(), a.rules.se(),
			a.cost.mean(), a.turns.mean(), a.secs.mean(), verdict(n, a, base))
		if a.errors > 0 {
			fmt.Fprintf(&b, "|  ↳ %d errored runs excluded | | | | | | | |\n", a.errors)
		}
	}
	writeTaskTable(&b, rs, names)
	fmt.Fprintln(&b, "\nVerdicts compare to baseline and need a gap of two standard errors.")
	_, err = io.WriteString(w, b.String())
	return err
}

// verdict says whether a variant differs from baseline by more than two
// combined standard errors on pass rate, rules, or cost.
func verdict(name string, a, base *agg) string {
	if base == nil || name == "baseline" {
		return ""
	}
	diff := func(x, y stat) int {
		gap := x.mean() - y.mean()
		se := math.Hypot(x.se(), y.se())
		switch {
		case se == 0 && gap == 0, math.Abs(gap) <= 2*se:
			return 0
		case gap > 0:
			return 1
		default:
			return -1
		}
	}
	p, r, c := diff(a.pass, base.pass), diff(a.rules, base.rules), diff(a.cost, base.cost)
	switch {
	case p < 0 || r < 0:
		return "worse"
	case p > 0 || r > 0:
		return "better"
	case c < 0:
		return "cheaper"
	case c > 0:
		return "costlier"
	default:
		return "no clear change"
	}
}

// writeTaskTable shows pass rate per variant and task, so a line that only
// matters for one kind of job is not averaged away.
func writeTaskTable(b *strings.Builder, rs []Result, variants []string) {
	ts := tasks()
	cells := map[[2]string]*stat{}
	for _, r := range rs {
		if r.Error != "" {
			continue
		}
		k := [2]string{r.Variant, r.Task}
		if cells[k] == nil {
			cells[k] = &stat{}
		}
		cells[k].add(b2f(r.Pass))
	}
	fmt.Fprint(b, "\n| pass rate | ")
	for _, t := range ts {
		fmt.Fprintf(b, "%s | ", t.ID)
	}
	fmt.Fprint(b, "\n|---|")
	for range ts {
		fmt.Fprint(b, "---|")
	}
	fmt.Fprintln(b)
	for _, v := range variants {
		fmt.Fprintf(b, "| %s | ", v)
		for _, t := range ts {
			if c := cells[[2]string{v, t.ID}]; c != nil {
				fmt.Fprintf(b, "%.2f (%d) | ", c.mean(), int(c.n))
			} else {
				fmt.Fprint(b, "– | ")
			}
		}
		fmt.Fprintln(b)
	}
}
