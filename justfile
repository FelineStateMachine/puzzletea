version := `git describe --tags --always --dirty 2>/dev/null || echo "dev"`
ldflags := "-X github.com/FelineStateMachine/puzzletea/internal/buildinfo.Stamped=" + version

# Build the binary (default recipe).
build:
    go build -ldflags '{{ldflags}}' -o puzzletea

# Build and run.
run: build
    ./puzzletea

# Run all tests.
test:
    go test ./...

# Run tests in short mode (skips slow generator tests).
test-short:
    go test -short ./...

# Run linter.
lint:
    golangci-lint run ./...

check:
    just lint
    just diagnostic

diagnostic:
    rg --files -g '*.go' -0 | xargs -0 gopls check -severity=hint

# Format all Go files with gofumpt.
fmt:
    gofumpt -w .

# Render visual fixture output for one game or the whole suite.
render game="all":
    @if [ "{{game}}" = "all" ]; then \
        find . -path '*/testdata/visual_states.jsonl' | sort | while read -r file; do \
            printf '== %s ==\n' "$file"; \
            go run . test "$file"; \
            printf '\n'; \
        done; \
    else \
        go run . test "{{game}}/testdata/visual_states.jsonl"; \
    fi

# Tidy module dependencies.
tidy:
    go mod tidy

# Install the binary to $GOPATH/bin.
install:
    go install -ldflags '{{ldflags}}'

# Remove build artifacts.
clean:
    rm -f puzzletea
    rm -rf dist

# Generate VHS GIFs (requires vhs: https://github.com/charmbracelet/vhs).
vhs: build
    vhs vhs/menu.tape
    vhs vhs/tour.tape
    vhs vhs/elo.tape
    vhs vhs/print.tape
    vhs vhs/fillomino.tape
    vhs vhs/rippleeffect.tape
    vhs vhs/nonogram.tape
    vhs vhs/nurikabe.tape
    vhs vhs/sudoku.tape
    vhs vhs/sudokurgb.tape
    vhs vhs/spellpuzzle.tape
    vhs vhs/shikaku.tape
    vhs vhs/takuzu.tape
    vhs vhs/takuzuplus.tape
    vhs vhs/wordsearch.tape
    vhs vhs/hashiwokakero.tape
    vhs vhs/help.tape
    vhs vhs/hitori.tape
    vhs vhs/lightsout.tape
    vhs vhs/netwalk.tape
    vhs vhs/stats.tape

# Score AGENTS.md variants with headless Claude Code runs (see tools/agenteval).
agenteval *args:
    go run ./tools/agenteval {{args}}
