package cmd

import (
	"fmt"
	"io"
	"math"
	"sort"
	"text/tabwriter"
	"time"

	"github.com/FelineStateMachine/puzzletea/store"
	"github.com/spf13/cobra"
)

const (
	minGameSolves = 5
	coldRatio     = 1.25
	hotRatio      = 0.8
)

var eloReportCmd = &cobra.Command{
	Use:    "elo-report",
	Short:  "Fit solve time against graded Elo",
	Hidden: true,
	Long: "Fit log active solve time against graded Elo across completed games. " +
		"A game whose solves run slower than the pooled fit predicts is cold (its Elo underrates it); " +
		"faster is hot (its Elo overrates it).",
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := loadActiveConfig()
		s, err := openStoreFn(cfg.DBPath)
		if err != nil {
			return err
		}
		defer s.Close()

		solves, err := s.ListTimedSolves()
		if err != nil {
			return err
		}
		return writeEloReport(cmd.OutOrStdout(), fitEloTimes(solves))
	},
}

func init() {
	RootCmd.AddCommand(eloReportCmd)
}

type logTimeFit struct {
	n         int
	intercept float64
	slope     float64
	r         float64
	ok        bool
}

func fitLogTime(elos, logSeconds []float64) logTimeFit {
	n := len(elos)
	fit := logTimeFit{n: n}
	if n < 2 {
		return fit
	}
	var mx, my float64
	for i := range n {
		mx += elos[i]
		my += logSeconds[i]
	}
	mx /= float64(n)
	my /= float64(n)
	var sxx, syy, sxy float64
	for i := range n {
		dx, dy := elos[i]-mx, logSeconds[i]-my
		sxx += dx * dx
		syy += dy * dy
		sxy += dx * dy
	}
	if sxx == 0 {
		fit.intercept = my
		return fit
	}
	fit.slope = sxy / sxx
	fit.intercept = my - fit.slope*mx
	if syy > 0 {
		fit.r = sxy / math.Sqrt(sxx*syy)
	}
	fit.ok = true
	return fit
}

func (f logTimeFit) predict(elo float64) float64 {
	return f.intercept + f.slope*elo
}

func (f logTimeFit) eloPerDoubling() (float64, bool) {
	if !f.ok || f.slope <= 0 {
		return 0, false
	}
	return math.Ln2 / f.slope, true
}

type gameEloFit struct {
	gameType string
	n        int
	minElo   int
	maxElo   int
	median   time.Duration
	ratio    float64
	fit      logTimeFit
	verdict  string
}

type eloReport struct {
	pooled logTimeFit
	games  []gameEloFit
}

func fitEloTimes(solves []store.TimedSolve) eloReport {
	var elos, logs []float64
	byGame := map[string][]store.TimedSolve{}
	for _, s := range solves {
		if s.ActivePlay <= 0 {
			continue
		}
		elos = append(elos, float64(s.Elo))
		logs = append(logs, math.Log(s.ActivePlay.Seconds()))
		byGame[s.GameType] = append(byGame[s.GameType], s)
	}
	report := eloReport{pooled: fitLogTime(elos, logs)}

	for gameType, group := range byGame {
		g := gameEloFit{gameType: gameType, n: len(group), minElo: group[0].Elo, maxElo: group[0].Elo}
		ge := make([]float64, len(group))
		gl := make([]float64, len(group))
		times := make([]time.Duration, len(group))
		var resid float64
		for i, s := range group {
			ge[i] = float64(s.Elo)
			gl[i] = math.Log(s.ActivePlay.Seconds())
			times[i] = s.ActivePlay
			resid += gl[i] - report.pooled.predict(ge[i])
			g.minElo = min(g.minElo, s.Elo)
			g.maxElo = max(g.maxElo, s.Elo)
		}
		sort.Slice(times, func(a, b int) bool { return times[a] < times[b] })
		g.median = times[len(times)/2]
		g.ratio = math.Exp(resid / float64(len(group)))
		g.fit = fitLogTime(ge, gl)
		g.verdict = verdictFor(g.n, g.ratio)
		report.games = append(report.games, g)
	}
	sort.Slice(report.games, func(a, b int) bool {
		return report.games[a].ratio > report.games[b].ratio
	})
	return report
}

func verdictFor(n int, ratio float64) string {
	switch {
	case n < minGameSolves:
		return "few solves"
	case ratio >= coldRatio:
		return "cold"
	case ratio <= hotRatio:
		return "hot"
	default:
		return "ok"
	}
}

func writeEloReport(w io.Writer, report eloReport) error {
	if report.pooled.n == 0 {
		_, err := fmt.Fprintln(w, "No completed games with graded Elo and recorded play time yet.")
		return err
	}
	if report.pooled.n < 2 {
		// One solve fits no curve: its ratio would be its raw seconds.
		_, err := fmt.Fprintln(w, "Only 1 completed game with graded Elo and recorded play time. The report needs at least 2.")
		return err
	}
	if _, err := fmt.Fprintf(w, "Pooled fit over %d solves: ln(seconds) = %.3f + %.5f * Elo, r = %.2f",
		report.pooled.n, report.pooled.intercept, report.pooled.slope, report.pooled.r); err != nil {
		return err
	}
	if d, ok := report.pooled.eloPerDoubling(); ok {
		if _, err := fmt.Fprintf(w, ", time doubles every %.0f Elo", d); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w, "\nRatio is actual over predicted solve time: above 1 runs cold, below 1 runs hot."); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "GAME\tSOLVES\tELO RANGE\tMEDIAN\tRATIO\tELO/DOUBLING\tR\tVERDICT"); err != nil {
		return err
	}
	for _, g := range report.games {
		doubling, r := "-", "-"
		if d, ok := g.fit.eloPerDoubling(); ok && g.n >= minGameSolves {
			doubling = fmt.Sprintf("%.0f", d)
		}
		if g.fit.ok && g.n >= minGameSolves {
			r = fmt.Sprintf("%.2f", g.fit.r)
		}
		if _, err := fmt.Fprintf(tw, "%s\t%d\t%d-%d\t%s\t%.2f\t%s\t%s\t%s\n",
			g.gameType, g.n, g.minElo, g.maxElo, g.median.Round(time.Second), g.ratio, doubling, r, g.verdict,
		); err != nil {
			return err
		}
	}
	return tw.Flush()
}
