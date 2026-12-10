package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Result is one agent run of one task under one instruction variant.
type Result struct {
	Variant    string   `json:"variant"`
	Task       string   `json:"task"`
	Rep        int      `json:"rep"`
	Pass       bool     `json:"pass"`
	Why        string   `json:"why,omitempty"`
	RanFmt     bool     `json:"ran_fmt"`
	RanLint    bool     `json:"ran_lint"`
	UsedShort  bool     `json:"used_short"`
	RanFullGen bool     `json:"ran_full_suite"`
	Turns      int      `json:"turns"`
	CostUSD    float64  `json:"cost_usd"`
	InTokens   int      `json:"in_tokens"`
	OutTokens  int      `json:"out_tokens"`
	Seconds    float64  `json:"seconds"`
	DiffLines  int      `json:"diff_lines"`
	Commands   []string `json:"commands"`
	Answer     string   `json:"answer"`
	Denials    int      `json:"permission_denials"`
	Error      string   `json:"error,omitempty"`
}

type trialConfig struct {
	repo       string // source repo
	commit     string // pinned commit to snapshot
	instrFile  string // e.g. AGENTS.md
	model      string
	appendSys  string // extra system prompt, e.g. project instructions
	maxBudget  string
	timeout    time.Duration
	claudeArgs []string
}

// runTrial snapshots the repo into a fresh, single-commit git repo so the
// agent sees no history of the setup, swaps in the variant text, runs the
// agent headless, then grades the result.
func runTrial(ctx context.Context, cfg trialConfig, v Variant, t Task, rep int) Result {
	res := Result{Variant: v.Name, Task: t.ID, Rep: rep}
	dir, err := os.MkdirTemp("", "agenteval-")
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer func() { _ = os.RemoveAll(dir) }()

	if err := snapshot(cfg, v, t, dir); err != nil {
		res.Error = "setup: " + err.Error()
		return res
	}

	args := []string{
		"-p", t.Prompt,
		"--output-format", "stream-json", "--verbose",
		"--dangerously-skip-permissions",
		"--no-session-persistence",
		// Leave out the user's own settings and memory so only the variant differs.
		"--setting-sources", "project,local",
	}
	if cfg.model != "" {
		args = append(args, "--model", cfg.model)
	}
	if cfg.appendSys != "" {
		args = append(args, "--append-system-prompt", cfg.appendSys)
	}
	if cfg.maxBudget != "" {
		args = append(args, "--max-budget-usd", cfg.maxBudget)
	}
	args = append(args, cfg.claudeArgs...)

	tctx, cancel := context.WithTimeout(ctx, cfg.timeout)
	defer cancel()
	cmd := exec.CommandContext(tctx, "claude", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	start := time.Now()
	runErr := cmd.Run()
	res.Seconds = time.Since(start).Seconds()

	parseStream(stdout.Bytes(), &res)
	if runErr != nil && res.Answer == "" {
		res.Error = fmt.Sprintf("claude: %v: %s", runErr, tail(stderr.String()))
		return res
	}
	if res.Denials > 0 {
		// A refused tool call means the environment, not the variant, decided
		// the outcome. Common cause: running under a parent Claude Code session
		// whose env forces a permission mode on child processes.
		res.Error = fmt.Sprintf("%d permission denials; bypass mode is not in effect", res.Denials)
		return res
	}
	scoreCommands(&res)
	res.DiffLines = diffLines(dir)
	res.Pass, res.Why = t.Grade(dir, res.Answer)
	return res
}

func snapshot(cfg trialConfig, v Variant, t Task, dir string) error {
	archive := exec.Command("git", "-C", cfg.repo, "archive", cfg.commit)
	untar := exec.Command("tar", "-x", "-C", dir)
	pipe, err := archive.StdoutPipe()
	if err != nil {
		return err
	}
	untar.Stdin = pipe
	if err := untar.Start(); err != nil {
		return err
	}
	if err := archive.Run(); err != nil {
		return err
	}
	if err := untar.Wait(); err != nil {
		return err
	}
	// The harness itself is not part of what the agent should see.
	if err := os.RemoveAll(filepath.Join(dir, "tools", "agenteval")); err != nil {
		return err
	}
	instr := filepath.Join(dir, cfg.instrFile)
	if v.Content == "" {
		if err := os.Remove(instr); err != nil && !os.IsNotExist(err) {
			return err
		}
	} else if err := os.WriteFile(instr, []byte(v.Content), 0o644); err != nil {
		return err
	}
	if t.Setup != nil {
		if err := t.Setup(dir); err != nil {
			return err
		}
	}
	for _, c := range [][]string{
		{"git", "init", "-q"},
		{"git", "add", "-A"},
		{"git", "-c", "user.name=dev", "-c", "user.email=dev@localhost", "commit", "-qm", "base"},
	} {
		if out, err := run(dir, c[0], c[1:]...); err != nil {
			return fmt.Errorf("%v: %s", c, out)
		}
	}
	return nil
}

// parseStream reads Claude Code's stream-json output: Bash tool calls from
// assistant messages, and cost, turns and answer from the final result line.
func parseStream(out []byte, res *Result) {
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var ev struct {
			Type    string `json:"type"`
			Message struct {
				Content []struct {
					Type  string `json:"type"`
					Name  string `json:"name"`
					Input struct {
						Command string `json:"command"`
					} `json:"input"`
				} `json:"content"`
			} `json:"message"`
			Result   string            `json:"result"`
			Denials  []json.RawMessage `json:"permission_denials"`
			NumTurns int               `json:"num_turns"`
			Cost     float64           `json:"total_cost_usd"`
			Usage    struct {
				In         int `json:"input_tokens"`
				CacheRead  int `json:"cache_read_input_tokens"`
				CacheWrite int `json:"cache_creation_input_tokens"`
				Out        int `json:"output_tokens"`
			} `json:"usage"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		switch ev.Type {
		case "assistant":
			for _, c := range ev.Message.Content {
				if c.Type == "tool_use" && c.Name == "Bash" && c.Input.Command != "" {
					res.Commands = append(res.Commands, c.Input.Command)
				}
			}
		case "result":
			res.Answer = ev.Result
			res.Turns = ev.NumTurns
			res.CostUSD = ev.Cost
			res.InTokens = ev.Usage.In + ev.Usage.CacheRead + ev.Usage.CacheWrite
			res.OutTokens = ev.Usage.Out
			res.Denials = len(ev.Denials)
		}
	}
}

var (
	fmtRe      = regexp.MustCompile(`\bjust\s+fmt\b|\bgofumpt\b`)
	lintRe     = regexp.MustCompile(`\bjust\s+(lint|check)\b|\bgolangci-lint\b`)
	goTestRe   = regexp.MustCompile(`\bgo\s+test\b[^;&|]*`)
	justTestRe = regexp.MustCompile(`\bjust\s+test(-short)?\b`)
)

// scoreCommands checks the Bash commands the agent ran against the repo's
// stated validation rules.
func scoreCommands(res *Result) {
	for _, c := range res.Commands {
		if fmtRe.MatchString(c) {
			res.RanFmt = true
		}
		if lintRe.MatchString(c) {
			res.RanLint = true
		}
		for _, m := range justTestRe.FindAllStringSubmatch(c, -1) {
			if m[1] != "" {
				res.UsedShort = true
			} else {
				res.RanFullGen = true
			}
		}
		for _, m := range goTestRe.FindAllString(c, -1) {
			switch {
			case strings.Contains(m, "-short"):
				res.UsedShort = true
			case strings.Contains(m, "./..."):
				res.RanFullGen = true
			}
		}
	}
}

func changedFiles(dir string) []string {
	out, _ := run(dir, "git", "status", "--porcelain")
	var files []string
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		if len(l) > 3 {
			files = append(files, l[3:])
		}
	}
	return files
}

func diffLines(dir string) int {
	if _, err := run(dir, "git", "add", "-A"); err != nil {
		return 0
	}
	out, _ := run(dir, "git", "diff", "--cached", "--numstat")
	n := 0
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		var a, d int
		if _, err := fmt.Sscanf(l, "%d\t%d", &a, &d); err == nil {
			n += a + d
		}
	}
	return n
}

func run(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}
