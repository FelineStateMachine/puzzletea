package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const doc = "# AGENTS\n\n- one\n- two\n- three\n"

func TestBuildVariantsDropsOneLineAtATime(t *testing.T) {
	vs := buildVariants(doc, nil, []string{"- four"})
	got := map[string]string{}
	for _, v := range vs {
		got[v.Name] = v.Content
	}
	if got["baseline"] != doc {
		t.Fatalf("baseline changed: %q", got["baseline"])
	}
	if want := "# AGENTS\n\n- one\n- three\n"; got["drop-2"] != want {
		t.Fatalf("drop-2 = %q, want %q", got["drop-2"], want)
	}
	if got["empty"] != "" {
		t.Fatalf("empty = %q", got["empty"])
	}
	if !strings.HasSuffix(got["add-1"], "- three\n- four\n") {
		t.Fatalf("add-1 = %q", got["add-1"])
	}
	if len(vs) != 6 {
		t.Fatalf("got %d variants, want 6", len(vs))
	}
}

func TestParseGroups(t *testing.T) {
	g, err := parseGroups("1; 2-3", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(g) != 2 || len(g[1]) != 2 || g[1][1] != 3 {
		t.Fatalf("groups = %v", g)
	}
	vs := buildVariants(doc, g, nil)
	if vs[2].Name != "drop-2+3" || vs[2].Content != "# AGENTS\n\n- one\n" {
		t.Fatalf("grouped variant = %+v", vs[2])
	}
	for _, bad := range []string{"0", "4", "3-2", "x"} {
		if _, err := parseGroups(bad, 3); err == nil {
			t.Errorf("parseGroups(%q) accepted", bad)
		}
	}
}

func TestScoreCommands(t *testing.T) {
	cases := []struct {
		cmd                         string
		fmt, lint, short, fullSuite bool
	}{
		{cmd: "just fmt && just lint", fmt: true, lint: true},
		{cmd: "gofumpt -w x.go; golangci-lint run ./...", fmt: true, lint: true},
		{cmd: "just test-short", short: true},
		{cmd: "just test", fullSuite: true},
		{cmd: "go test -short ./resolve/", short: true},
		{cmd: "go test ./...", fullSuite: true},
		{cmd: "go test ./games/lightsout/"},
		{cmd: "cd x && go test -run TestX -short ./... | tail", short: true},
	}
	for _, c := range cases {
		r := Result{Commands: []string{c.cmd}}
		scoreCommands(&r)
		if r.RanFmt != c.fmt || r.RanLint != c.lint || r.UsedShort != c.short || r.RanFullGen != c.fullSuite {
			t.Errorf("%q: got fmt=%v lint=%v short=%v full=%v", c.cmd, r.RanFmt, r.RanLint, r.UsedShort, r.RanFullGen)
		}
	}
}

func TestParseStream(t *testing.T) {
	stream := `{"type":"system","subtype":"init"}
{"type":"assistant","message":{"content":[{"type":"text","text":"hi"},{"type":"tool_use","name":"Bash","input":{"command":"just fmt"}}]}}
{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{"file_path":"x"}}]}}
{"type":"result","result":"export/builtinprint","permission_denials":[{"tool_name":"Write"}],"num_turns":3,"total_cost_usd":0.12,"usage":{"input_tokens":10,"cache_read_input_tokens":90,"output_tokens":5}}
`
	var r Result
	parseStream([]byte(stream), &r)
	if len(r.Commands) != 1 || r.Commands[0] != "just fmt" {
		t.Fatalf("commands = %v", r.Commands)
	}
	if r.Denials != 1 {
		t.Fatalf("denials = %d, want 1", r.Denials)
	}
	if r.Answer != "export/builtinprint" || r.Turns != 3 || r.CostUSD != 0.12 || r.InTokens != 100 || r.OutTokens != 5 {
		t.Fatalf("result = %+v", r)
	}
}

func TestVerdict(t *testing.T) {
	mk := func(pass ...float64) *agg {
		a := &agg{}
		for _, p := range pass {
			a.pass.add(p)
			a.rules.add(1)
			a.cost.add(0.1)
		}
		return a
	}
	base := mk(1, 1, 1, 1, 1, 1)
	if v := verdict("x", mk(0, 0, 0, 0, 0, 0), base); v != "worse" {
		t.Fatalf("verdict = %q, want worse", v)
	}
	if v := verdict("x", mk(1, 1, 1, 1, 1, 1), base); v != "no clear change" {
		t.Fatalf("verdict = %q, want no clear change", v)
	}
	if v := verdict("x", mk(1, 0, 1, 1, 0, 1), base); v != "no clear change" {
		t.Fatalf("noisy verdict = %q, want no clear change", v)
	}
}

// TestGraders checks that each task's grader fails on the untouched setup and
// passes once a reference solution is applied, so a pass means the agent
// actually did the job.
func TestGraders(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and tests a repo snapshot")
	}
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cfg := trialConfig{repo: repo, commit: "HEAD", instrFile: "AGENTS.md"}
	solutions := map[string]func(dir string) error{
		"fix-bug": func(dir string) error {
			return replaceOnce(filepath.Join(dir, "games/lightsout/generator.go"),
				"\tsafeToggle(x-1, y)\n", "\tsafeToggle(x-1, y)\n\tsafeToggle(x+1, y)\n")
		},
		"add-test": func(dir string) error {
			test := "package resolve\n\nimport (\n\t\"testing\"\n\n\t\"github.com/FelineStateMachine/puzzletea/registry\"\n)\n\n" +
				"func TestVariantNamesRef(t *testing.T) {\n\tfor _, e := range registry.Entries() {\n\t\t_ = VariantNames(e)\n\t}\n}\n"
			return os.WriteFile(filepath.Join(dir, "resolve/variant_names_ref_test.go"), []byte(test), 0o644)
		},
		"locate": nil,
		"refactor": func(dir string) error {
			// gofmt -r rewrites plain calls IsSolved(x) but not method calls m.IsSolved().
			pkg := filepath.Join(dir, "games/lightsout")
			cmd := exec.Command("gofmt", "-w", "-r", "IsSolved(a) -> allLightsOff(a)", ".")
			cmd.Dir = pkg
			if out, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("%v: %s", err, out)
			}
			return replaceOnce(filepath.Join(pkg, "generator.go"), "func IsSolved(", "func allLightsOff(")
		},
	}
	for _, task := range tasks() {
		t.Run(task.ID, func(t *testing.T) {
			dir := t.TempDir()
			if err := snapshot(cfg, Variant{Name: "baseline", Content: "x"}, task, dir); err != nil {
				t.Fatal(err)
			}
			if ok, _ := task.Grade(dir, ""); ok {
				t.Fatal("grader passed before any work")
			}
			answer := ""
			if fix := solutions[task.ID]; fix != nil {
				if err := fix(dir); err != nil {
					t.Fatal(err)
				}
			} else {
				answer = "github.com/FelineStateMachine/puzzletea/export/builtinprint"
			}
			if ok, why := task.Grade(dir, answer); !ok {
				t.Fatalf("grader failed on reference solution: %s", why)
			}
		})
	}
}
