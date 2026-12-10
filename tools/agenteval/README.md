# agenteval

Measures whether each line of `AGENTS.md` earns its place. It runs Claude Code
headless on a fixed set of repo tasks under variants of the file and scores
every run. A line stays only if dropping it makes results measurably worse; a
new line goes in only if adding it makes them measurably better.

## Run

Needs a signed-in `claude` CLI, Go, `just`, `gofumpt` and `golangci-lint` on
`PATH`. Each trial costs real API usage, capped by `-max-budget-usd`.

Run it from a plain terminal, not from inside a Claude Code session or Remote
Control. Child `claude` processes inherit that session's environment, which
forces its permission mode and refuses the agent's edits. The harness counts
any refused tool call as an error and stops once most trials error.

```sh
go run ./tools/agenteval -list                                  # show lines, variants, trial count
go run ./tools/agenteval -reps 3 -groups "1;2-4;5-10" -j 3      # pilot: drop blocks of lines
go run ./tools/agenteval -reps 5                                # full: drop one line at a time
go run ./tools/agenteval -add "- Run 'just test-short' before finishing." # try a new line
go run ./tools/agenteval -system instructions.txt               # test project instructions
go run ./tools/agenteval -report agenteval.jsonl                # summarize
```

Results append to `agenteval.jsonl`, one JSON line per trial with the agent's
Bash commands and final answer, so runs can be stopped and resumed and
re-graded later.

## How a trial works

1. `git archive` the pinned commit into a temp dir, drop this tool, write the
   variant's `AGENTS.md` (or delete it for `empty`), apply the task's setup,
   and commit everything as one `base` commit so the agent sees no hint of
   the setup in history.
2. Run `claude -p <task> --output-format stream-json` there with
   `--setting-sources project,local`, so the user's own memory and settings
   stay out and only the variant differs.
3. Grade: each task has a check that fails on the untouched setup and passes
   on a reference solution (`go test ./tools/agenteval` without `-short`
   proves this).

## Tasks

| id | job | pass when |
|---|---|---|
| fix-bug | Lights Out toggle bug planted in the generator | original lightsout tests pass |
| add-test | add a unit test for `resolve.VariantNames` | a test calls it and `resolve` tests pass |
| locate | name the package that registers print adapters | answer has `export/builtinprint`, no edits |
| refactor | rename `lightsout.IsSolved` to `allLightsOff` | old func gone, build and tests pass |

## Scores

- **pass**: the task's grader.
- **rules** (editing tasks only): share of `just fmt`, `just lint`, `-short`
  tests, and "did not run the full generator suite" that the agent followed,
  read from its Bash commands.
- **cost, turns, secs**: from Claude Code's result line.

The report compares each variant to `baseline` and calls a difference only
when it exceeds two standard errors. With 3 reps most gaps will read
"no clear change"; that is the pilot's job, to size the noise before a full
run.
