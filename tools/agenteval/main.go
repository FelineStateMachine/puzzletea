// Command agenteval measures whether each line of the repo's agent-facing
// instructions (AGENTS.md) earns its place. It runs Claude Code headless on a
// fixed set of repo tasks under variants of the file (baseline, each line or
// group dropped, empty, candidate lines added) and scores every run.
//
//	go run ./tools/agenteval -reps 3 -groups "1;2-4;5-11" -out eval.jsonl
//	go run ./tools/agenteval -report eval.jsonl
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, "; ") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func main() {
	var (
		repo      = flag.String("repo", ".", "path to the puzzletea git repo")
		commit    = flag.String("commit", "HEAD", "commit to snapshot for every trial")
		instr     = flag.String("file", "AGENTS.md", "instruction file to vary")
		groups    = flag.String("groups", "", `drop these 1-based instruction lines together, e.g. "1;2-4;5-11" (default: one at a time)`)
		taskList  = flag.String("tasks", "", "comma-separated task ids (default: all)")
		variantRe = flag.String("variants", "", "comma-separated variant names to run (default: all)")
		reps      = flag.Int("reps", 3, "runs per variant and task")
		jobs      = flag.Int("j", 2, "trials to run in parallel")
		model     = flag.String("model", "", "model passed to claude --model")
		sysFile   = flag.String("system", "", "file appended to the system prompt, e.g. project instructions")
		budget    = flag.String("max-budget-usd", "1", "per-trial spend cap passed to claude")
		timeout   = flag.Duration("timeout", 15*time.Minute, "per-trial timeout")
		out       = flag.String("out", "agenteval.jsonl", "results file (appended)")
		report    = flag.String("report", "", "print a summary of this results file and exit")
		list      = flag.Bool("list", false, "print variants and tasks, then exit")
		adds      multiFlag
	)
	flag.Var(&adds, "add", "candidate instruction line to test adding (repeatable)")
	flag.Parse()

	if *report != "" {
		if err := printReport(os.Stdout, *report); err != nil {
			fatal(err)
		}
		return
	}

	absRepo, err := filepath.Abs(*repo)
	if err != nil {
		fatal(err)
	}
	doc, err := run(absRepo, "git", "show", *commit+":"+*instr)
	if err != nil {
		fatal(fmt.Errorf("read %s at %s: %s", *instr, *commit, doc))
	}
	g, err := parseGroups(*groups, len(instructionLines(doc)))
	if err != nil {
		fatal(err)
	}
	variants := filterVariants(buildVariants(doc, g, adds), *variantRe)
	ts := filterTasks(tasks(), *taskList)

	if *list {
		lines := strings.Split(doc, "\n")
		for i, k := range instructionLines(doc) {
			fmt.Printf("%2d  %s\n", i+1, lines[k])
		}
		fmt.Println()
		for _, v := range variants {
			fmt.Println("variant", v.Name)
		}
		for _, t := range ts {
			fmt.Println("task   ", t.ID)
		}
		fmt.Printf("\n%d trials\n", len(variants)*len(ts)**reps)
		return
	}

	cfg := trialConfig{
		repo: absRepo, commit: *commit, instrFile: *instr, model: *model,
		maxBudget: *budget, timeout: *timeout,
	}
	if *sysFile != "" {
		b, err := os.ReadFile(*sysFile)
		if err != nil {
			fatal(err)
		}
		cfg.appendSys = string(b)
	}

	f, err := os.OpenFile(*out, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "close:", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	type job struct {
		v   Variant
		t   Task
		rep int
	}
	// Interleave reps across variants so a mid-run stop still leaves a
	// balanced sample.
	var queue []job
	for rep := 1; rep <= *reps; rep++ {
		for _, t := range ts {
			for _, v := range variants {
				queue = append(queue, job{v, t, rep})
			}
		}
	}

	var (
		mu   sync.Mutex
		done int
		errs int
		wg   sync.WaitGroup
		ch   = make(chan job)
	)
	enc := json.NewEncoder(f)
	for range max(*jobs, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range ch {
				r := runTrial(ctx, cfg, j.v, j.t, j.rep)
				mu.Lock()
				done++
				if err := enc.Encode(r); err != nil {
					fmt.Fprintln(os.Stderr, "write:", err)
				}
				status := "fail"
				if r.Pass {
					status = "pass"
				}
				if r.Error != "" {
					status = "error: " + r.Error
					errs++
					// Stop early when the setup, not the agent, is failing.
					if errs >= 3 && errs*2 > done {
						fmt.Fprintln(os.Stderr, "agenteval: most trials are erroring; stopping")
						stop()
					}
				}
				fmt.Fprintf(os.Stderr, "[%d/%d] %s %s #%d %s ($%.2f, %.0fs)\n",
					done, len(queue), r.Variant, r.Task, r.Rep, status, r.CostUSD, r.Seconds)
				mu.Unlock()
			}
		}()
	}
	for _, j := range queue {
		if ctx.Err() != nil {
			break
		}
		ch <- j
	}
	close(ch)
	wg.Wait()
}

func filterVariants(vs []Variant, names string) []Variant {
	if names == "" {
		return vs
	}
	keep := map[string]bool{}
	for _, n := range strings.Split(names, ",") {
		keep[strings.TrimSpace(n)] = true
	}
	var outV []Variant
	for _, v := range vs {
		if keep[v.Name] {
			outV = append(outV, v)
		}
	}
	return outV
}

func filterTasks(ts []Task, ids string) []Task {
	if ids == "" {
		return ts
	}
	keep := map[string]bool{}
	for _, n := range strings.Split(ids, ",") {
		keep[strings.TrimSpace(n)] = true
	}
	var outT []Task
	for _, t := range ts {
		if keep[t.ID] {
			outT = append(outT, t)
		}
	}
	return outT
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "agenteval:", err)
	os.Exit(1)
}
