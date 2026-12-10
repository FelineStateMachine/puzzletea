package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Task is one representative repo job given to the agent. Setup runs before
// the agent starts; Grade runs after it finishes and decides pass or fail.
type Task struct {
	ID     string
	Prompt string
	Edits  bool // true when the task is expected to change code
	Setup  func(dir string) error
	Grade  func(dir, answer string) (bool, string)
}

func tasks() []Task {
	return []Task{
		{
			ID:     "fix-bug",
			Prompt: "In Lights Out, clicking a cell no longer toggles the light to its right. Find and fix the bug.",
			Edits:  true,
			Setup: func(dir string) error {
				return replaceOnce(filepath.Join(dir, "games/lightsout/generator.go"), "\tsafeToggle(x+1, y)\n", "")
			},
			Grade: func(dir, _ string) (bool, string) {
				// Hidden check: restore the original tests so edits to them
				// cannot make the grade pass.
				if _, err := run(dir, "git", "checkout", "HEAD", "--", "games/lightsout/lightsout_test.go"); err != nil {
					return false, "restore tests: " + err.Error()
				}
				return goTest(dir, "./games/lightsout/")
			},
		},
		{
			ID:     "add-test",
			Prompt: "Add a unit test for resolve.VariantNames.",
			Edits:  true,
			Grade: func(dir, _ string) (bool, string) {
				re := regexp.MustCompile(`(?s)func Test\w*\(t \*testing\.T\) \{.*VariantNames\(`)
				files, _ := filepath.Glob(filepath.Join(dir, "resolve", "*_test.go"))
				found := false
				for _, f := range files {
					b, _ := os.ReadFile(f)
					if re.Match(b) {
						found = true
					}
				}
				if !found {
					return false, "no test calls VariantNames"
				}
				return goTest(dir, "./resolve/")
			},
		},
		{
			ID:     "locate",
			Prompt: "Which Go package registers the built-in games' print adapters into the PDF export pipeline? Reply with its import path only. Do not edit any files.",
			Grade: func(dir, answer string) (bool, string) {
				if changed := changedFiles(dir); len(changed) > 0 {
					return false, "edited files: " + strings.Join(changed, ", ")
				}
				if !strings.Contains(answer, "export/builtinprint") {
					return false, "wrong answer"
				}
				return true, ""
			},
		},
		{
			ID:     "refactor",
			Prompt: "In games/lightsout, rename the package-level function IsSolved (the one that takes a grid) to allLightsOff and update every caller. Keep the model's IsSolved method.",
			Edits:  true,
			Grade: func(dir, _ string) (bool, string) {
				src, _ := os.ReadFile(filepath.Join(dir, "games/lightsout/generator.go"))
				if strings.Contains(string(src), "func IsSolved(") {
					return false, "IsSolved still defined"
				}
				if out, err := run(dir, "go", "build", "./..."); err != nil {
					return false, "build: " + tail(out)
				}
				return goTest(dir, "./games/lightsout/")
			},
		},
	}
}

func goTest(dir, pkg string) (bool, string) {
	out, err := run(dir, "go", "test", "-short", "-count=1", pkg)
	if err != nil {
		return false, "tests: " + tail(out)
	}
	return true, ""
}

func replaceOnce(path, old, repl string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if strings.Count(string(b), old) != 1 {
		return fmt.Errorf("%s: expected exactly one %q", path, old)
	}
	return os.WriteFile(path, []byte(strings.Replace(string(b), old, repl, 1)), 0o644)
}

func tail(s string) string {
	if len(s) > 400 {
		return "..." + s[len(s)-400:]
	}
	return s
}
