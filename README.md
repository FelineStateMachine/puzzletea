# PuzzleTea

A terminal-based puzzle game collection built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

Fifteen puzzle games, Elo-targeted difficulty, daily and weekly deterministic challenges, XP progression, 365 theme options, and an explicit built-in registry plus metadata catalog for adding new games.

![PuzzleTea home screen](vhs/menu.gif)

![A tour of eight games](vhs/tour.gif)

## Features

- **15 puzzle games** -- Fillomino, Netwalk, Nonogram, Nurikabe, Ripple Effect, Shikaku, Sudoku, Sudoku RGB, Spell Puzzle, Word Search, Hashiwokakero, Hitori, Lights Out, Takuzu, Takuzu+
- **Daily puzzles** -- A unique puzzle generated each day using deterministic seeding. Same date, same puzzle for everyone. Streak tracking rewards consecutive daily completions.
- **Weekly gauntlet** -- Each ISO calendar week has a shared 99-puzzle ladder. The current week unlocks sequentially from `#01` to `#99`; past weeks can be reviewed from completed saves only.
- **XP and leveling** -- Per-category levels based on victories. Elo-rated puzzles yield XP from their recorded difficulty. Daily puzzles grant 2x XP, and weekly puzzles add slot-based bonus XP.
- **Stats dashboard** -- Profile level, daily streak status, weekly completion progress, victory counts, and XP progress bars per category.
- **365 color themes** -- Live-preview theme picker with WCAG-compliant contrast enforcement. Dark and light themes included.
- **Mouse support** -- Drag interactions in Nonogram, Nurikabe, Shikaku, Spell Puzzle, and Word Search; click-to-focus in Fillomino, Hashiwokakero, Hitori, Sudoku, Sudoku RGB, Takuzu, and Takuzu+; click-to-rotate in Netwalk; click-to-toggle in Lights Out.
- **Elo difficulty** -- Every game generates at any `0..3000` Elo target; board size and clue density scale with it. Saves store target and actual Elo.
- **Seeded puzzles** -- Share a seed string to generate identical puzzles across sessions and machines.
- **Save/load persistence** -- Games auto-save to SQLite. Resume any in-progress game by name.

## Games

| Game | Description | Board range (Elo 0 to 3000) |
|------|-------------|-------|
| **Fillomino** | Grow numbered regions to their exact sizes | 5x5 to 12x12 |
| **Nonogram** | Fill cells to match row and column hints | 5x5 to 20x20 |
| **Nurikabe** | Build islands while keeping one connected sea | 5x5 to 12x12 |
| **Ripple Effect** | Place digits in cages without violating ripple distance | 5x5 to 9x9 |
| **Shikaku** | Divide grid into rectangles matching cell counts | 5x5 to 12x12 |
| **Sudoku** | Classic 9x9 grid | 45 to 17 givens |
| **Sudoku RGB** | Fill a 9x9 grid with three symbols so each row, column, and box contains three of each | 60 to 24 givens |
| **Spell Puzzle** | Connect letters to reveal crossword words and bonus anagrams | 6 to 9 letters |
| **Word Search** | Find hidden words in a letter grid | 10x10 to 20x20 |
| **Hashiwokakero** | Connect islands with bridges | 7x7 to 13x13 |
| **Hitori** | Shade cells to eliminate duplicates | 5x5 to 12x12 |
| **Lights Out** | Toggle lights to turn all off | 3x3 to 9x9 |
| **Netwalk** | Rotate network tiles until every computer reaches the server | 5x5 to 13x13 |
| **Takuzu** | Fill grid with two symbols | 6x6 to 14x14 |
| **Takuzu+** | Fill grid with symbols plus `=` and `x` relation clues | 6x6 to 14x14 |

## Install

### Homebrew (macOS / Linux)

```bash
brew install FelineStateMachine/homebrew-tap/puzzletea
```

### AUR (Arch Linux)

```bash
yay -S puzzletea
```

### WinGet (Windows)

```powershell
winget install FelineStateMachine.puzzletea
```

### From release binaries

Download the latest binary for your platform from the [Releases](https://github.com/FelineStateMachine/puzzletea/releases) page.

### From source

Requires Go 1.24+.

```bash
go install github.com/FelineStateMachine/puzzletea@latest
```

Or clone and build:

```bash
git clone https://github.com/FelineStateMachine/puzzletea.git
cd puzzletea
just        # or: go build -o puzzletea
```

## Usage

Launch the interactive menu:

```
puzzletea
```

The home screen puts every destination one level deep. Each item shows live
status beside it and has an underlined shortcut letter that opens it directly:

- `Resume` reopens the most recently played unfinished puzzle
- `Daily` for the shared deterministic daily puzzle
- `Weekly` for the current or historical weekly gauntlet
- `Quick play` generates another puzzle from the last New puzzle settings
- `New puzzle` for a new puzzle from a checked pool of games/variants/board sizes, with a target Elo difficulty
- `Saved games` to browse saves by status tab, filter them with `/`, and abandon unfinished ones with `x`
- `Stats`, `Guides`, `Theme`, `Export`, and `Quit`

Leaving a puzzle with `esc` returns to the screen it was opened from.

New puzzle replaces the old separate Seeded flow. Check one or more leaf nodes,
enter an Elo value from `0` to `3000`, and generate one puzzle. If exactly one
leaf is checked, the seed field is enabled and a nonblank seed resumes the
matching deterministic save when one already exists. If multiple leaves are
checked, PuzzleTea picks one checked leaf uniformly at random and disables the
seed field because the selected game is intentionally random. The puzzle pool
and last Elo are saved in `~/.puzzletea/config.json`, and Quick play reuses them.

Weekly gauntlets use ISO weeks. The home screen shows the active challenge, for
example `Week 10, puzzle 7 of 99`. Current-week puzzles unlock one at a time;
older weeks are review-only.

Start a new game directly:

```bash
puzzletea new nonogram
puzzletea new sudoku --difficulty 2400
puzzletea new ripeto --difficulty 600
puzzletea new hashi --difficulty 1500
```

Game names and aliases are matched case-insensitively after normalizing spaces,
hyphens, and underscores.

`--difficulty` accepts an Elo from `0` through `3000`. Without it each game uses
its default Elo. PuzzleTea records `target_difficulty_elo`,
`actual_difficulty_elo`, and `difficulty_confidence` in the save metadata.

Named difficulty presets such as `easy` or `"Hard 10x10"` were retired in favor
of Elo. Saves and stats recorded under those names keep their history: a
database migration gives each such record the Elo its preset used.

Resume and manage saved games:

```bash
puzzletea list                     # show saved games
puzzletea list --all               # include abandoned games
puzzletea continue amber-falcon    # resume by name
```

Use seeds for deterministic puzzle generation:

```bash
# Deterministically selects game and puzzle from one seed.
puzzletea new --set-seed myseed

# Deterministically generates a puzzle for a chosen game and Elo.
puzzletea new nonogram --difficulty 2600 --with-seed myseed
```

One seed at three Elo targets: Sudoku drops clues and Nonogram grows the board.

![Elo ladder](vhs/elo.gif)

For interactive seeded play, use `New puzzle`, check exactly one leaf, and enter the
seed there. With multiple checked leaves, the seed field is intentionally
disabled.

Export printable puzzle sets to JSONL:

```bash
# Stream JSONL to stdout (redirect if desired)
puzzletea new nonogram --difficulty 100 --export 2 > nonogram-small-set.jsonl

# Write to a file
puzzletea new nonogram --difficulty 100 -e 6 -o nonogram-small-set.jsonl

# Deterministic export with --with-seed
puzzletea new sudoku --export 10 -o sudoku-issue-01.jsonl --with-seed zine-issue-01

# Elo-targeted export
puzzletea new sudoku --export 10 --difficulty 1500 -o sudoku-1500.jsonl
```

Render one or more JSONL packs into a print PDF:

![Exporting a print pack](vhs/print.gif)

```bash
puzzletea export-pdf nonogram-small-set.jsonl -o issue-01.pdf --shuffle-seed issue-01 --volume 1 --title "Catacombs & Pines"
```

`--title` sets the pack subtitle (title page, and outside cover when enabled), and `--volume` sets the volume number.
`half-letter` renders a plain booklet interior with no cover block.
`duplex-booklet` automatically includes the 4-page black-ink cover block with blank inside covers, and the actual cover color comes from the physical stock you print on.
When `duplex-booklet` is enabled, the title page shifts to logical page 3 so the first two and last two pages stay on cover stock.
Page count is always auto-padded to a multiple of 4 for booklet printing.

Use `--sheet-layout duplex-booklet` to emit a landscape US Letter PDF with two portrait half-letter booklet pages per sheet side:

```bash
puzzletea export-pdf nonogram-small-set.jsonl -o issue-01-duplex.pdf --shuffle-seed issue-01 --volume 1 --title "Catacombs & Pines" --sheet-layout duplex-booklet
```

`duplex-booklet` is meant for duplex printing without printer-side booklet mode. Print landscape on short edge.

Font license note (Atkinson Hyperlegible Next):

- Follow the SIL OFL 1.1 requirements in `export/pdf/fonts/AtkinsonHyperlegibleNext-OFL.txt`.
- Do not sell the font files by themselves.
- If redistributing fonts with software, include the copyright notice and OFL text.
- Modified font versions must keep OFL terms, and modified names must respect Reserved Font Name rules.

JSONL exports include Elo metadata when generation produced a difficulty
report. PDF ordering and difficulty stars prefer actual Elo, then target Elo.
Older JSONL records that name a retired difficulty preset use that preset's Elo.

`Lights Out` is currently excluded from export because it does not translate cleanly to paper workflows.

Override the color theme:

```bash
puzzletea --theme "Catppuccin Mocha"
```

Flag aliases on the root command also work:

```bash
puzzletea --new nonogram:classic
puzzletea --continue amber-falcon
```

### CLI Aliases

Several shorthand names are accepted for games: `polyomino`/`regions` for Fillomino, `hashi`/`bridges` for Hashiwokakero, `lights` for Lights Out, `network` for Netwalk, `islands`/`sea` for Nurikabe, `ripple` for Ripple Effect, `spell`/`spellpuzzle` for Spell Puzzle, `rgb sudoku`/`ripeto`/`sudoku ripeto` for Sudoku RGB, `binairo`/`binary` for Takuzu, `takuzu plus`/`binario+`/`binario plus` for Takuzu+, `words`/`wordsearch`/`ws` for Word Search, and `rectangles` for Shikaku.

## Controls

### Global

| Key | Action |
|-----|--------|
| `Enter` | Select |
| `Escape` | Return to the menu or go back |
| `Ctrl+R` | Reset puzzle |
| `Ctrl+H` | Toggle full help |
| `Ctrl+C` | Quit |

### Navigation

Arrow keys, WASD, and Vim bindings (`hjkl`) are supported for grid movement across all games.

### Mouse

Nonogram, Nurikabe, Shikaku, Spell Puzzle, and Word Search support drag interactions. Fillomino, Hashiwokakero, Hitori, Sudoku, Sudoku RGB, Takuzu, and Takuzu+ support mouse focus or click-to-cycle interactions. Netwalk supports click-to-rotate and right-click lock toggles. Lights Out supports click to toggle. See each game's help for details.

## Game Persistence

Games are automatically saved to `~/.puzzletea/history.db` (SQLite). Navigating away saves progress; quitting with `Ctrl+C` marks the game as abandoned. Completed games are preserved and can be revisited.

Daily and current-week weekly puzzles keep a single deterministic save per seed/week slot. Completed weekly puzzles from prior weeks reopen in review mode and are not modified when viewed again.

## Previews

### Fillomino
Grow numbered regions so each connected region reaches its exact size.

![Fillomino](vhs/fillomino.gif)

[Game details and controls](games/fillomino/README.md)

### Ripple Effect
Place digits in cages while keeping matching values outside each other’s ripple distance.

![Ripple Effect](vhs/rippleeffect.gif)

[Game details and controls](games/rippleeffect/README.md)

### Nonogram
Fill cells to match row and column hints.

![Nonogram](vhs/nonogram.gif)

[Game details and controls](games/nonogram/README.md)

### Nurikabe
Build islands from clues while keeping one connected sea.

![Nurikabe](vhs/nurikabe.gif)

[Game details and controls](games/nurikabe/README.md)

### Shikaku
Divide the grid into rectangles, where each rectangle contains exactly the number of cells shown in its clue.

![Shikaku](vhs/shikaku.gif)

[Game details and controls](games/shikaku/README.md)

### Sudoku
Classic 9x9 number placement puzzle.

![Sudoku](vhs/sudoku.gif)

[Game details and controls](games/sudoku/README.md)

### Sudoku RGB
Fill the grid with three symbols so every row, column, and box contains `{1,1,1,2,2,2,3,3,3}`.

![Sudoku RGB](vhs/sudokurgb.gif)

[Game details and controls](games/sudokurgb/README.md)

### Word Search
Find hidden words in a letter grid.

![Word Search](vhs/wordsearch.gif)

[Game details and controls](games/wordsearch/README.md)

### Spell Puzzle
Connect letters from a fixed bank to reveal a crossword and score bonus words.

![Spell Puzzle](vhs/spellpuzzle.gif)

[Game details and controls](games/spellpuzzle/README.md)

### Hashiwokakero
Connect islands with bridges.

![Hashiwokakero](vhs/hashiwokakero.gif)

[Game details and controls](games/hashiwokakero/README.md)

### Hitori
Shade cells to eliminate duplicate numbers.

![Hitori](vhs/hitori.gif)

[Game details and controls](games/hitori/README.md)

### Lights Out
Toggle lights to turn all off.

![Lights Out](vhs/lightsout.gif)

[Game details and controls](games/lightsout/README.md)

### Netwalk
Rotate network tiles until every computer reaches the server in one loop-free tree.

![Netwalk](vhs/netwalk.gif)

[Game details and controls](games/netwalk/README.md)

### Takuzu
Fill the grid with two symbols following three simple rules.

![Takuzu](vhs/takuzu.gif)

[Game details and controls](games/takuzu/README.md)

### Takuzu+
Fill the grid with two symbols while obeying the normal Takuzu rules plus fixed relation clues.

![Takuzu+](vhs/takuzuplus.gif)

[Game details and controls](games/takuzuplus/README.md)

## Building and Testing

[just](https://github.com/casey/just) is used as the command runner:

```bash
just              # build
just run          # build and run
just test         # run tests (go test ./...)
just test-short   # run tests, skipping slow generator tests
just lint         # run golangci-lint
just fmt          # format with gofumpt
just tidy         # go mod tidy
just install      # install to $GOPATH/bin
just clean        # remove build artifacts
just vhs          # generate all VHS GIF previews
```

Run a single package's tests:

```bash
go test ./nonogram/
go test ./sudoku/ -run TestGenerateGrid
```

All code must pass `gofumpt` and `golangci-lint` before committing. CI runs both on every PR.

## Adding a New Puzzle

PuzzleTea uses an explicit built-in registry plus a metadata catalog. To add a new puzzle type:

### 1. Create the game package

Create a directory (e.g., `mypuzzle/`) with these files:

| File | Purpose |
|------|---------|
| `gamemode.go` | Generator parameter struct, `eloBands`, package-level `Definition`, and the built-in `Entry` |
| `model.go` | `Model` struct implementing `game.Gamer` |
| `export.go` | `Save` struct, `GetSave()`, `ImportModel()` for persistence |
| `keys.go` | Game-specific `KeyMap` struct |
| `style.go` | lipgloss styling and rendering helpers |
| `generator.go` | Puzzle generation logic (if applicable) |
| `elo.go` | `spawnElo`, Elo-targeted generation and `difficulty.Report` scoring |
| `grid.go` | Grid type and serialization (for grid-based games) |
| `help.md` | Embedded rules/help content wired into the runtime entry |
| `print_adapter.go` | Optional printable export adapter for JSONL/PDF support |
| `mypuzzle_test.go` | Tests (table-driven, save/load round-trip, generator validation) |
| `README.md` | Game docs: rules, controls table, how difficulty scales, quick start examples |

Difficulty is an Elo from `0` to `3000`, never a named preset. A game lists its
generator parameters easiest first in `eloBands`; `spawnElo` picks a row with
`difficulty.Band(elo, len(eloBands))`, tunes it to the exact Elo, and returns a
`difficulty.Report`. Register it with
`gameentry.NewEntry(gameentry.EntrySpec{..., DefaultElo: 1500, Elo: game.EloFunc(spawnElo)})`.

### 2. Wire it into the built-in registry

Edit the built-in registry once:

- **`registry/registry.go`**: Import the package and add its exported `Entry` to `all` (maintain alphabetical order).

The game package's `Definition` owns:

- canonical name
- description
- aliases
- variants, when a game has more than one rule set (one default variant is
  built from the game name otherwise)
- help content
- save/import function

The `catalog` package is built from the registered entries and remains the pure
metadata index for names and aliases. Every registered game takes part in daily
and weekly puzzles at its default Elo.

### 3. Add a VHS preview

- Create `vhs/<game>.tape` following the format in existing tapes: a `Set` block, then
  `Source vhs/setup.tape`, then `puzzletea new <game> --difficulty <elo> --with-seed <seed>`.
  The setup builds the binary, puts it on `PATH` and runs with an empty scratch `HOME`, so
  recordings start as a first-time player and never touch your saves.
- Prefer CLI launches and home-screen shortcut letters over counted arrow presses, so menu
  changes do not break the tape.
- Add the tape to the `vhs` target in the `justfile`.

### 4. Verify

```bash
just fmt
just lint
just test-short
```

See any existing game package (e.g., `nonogram/`) for the full pattern, and `AGENTS.md` for detailed conventions.

## License

[MIT](LICENSE)

## Research References

Elo difficulty scoring and game-specific heuristics were informed by public
puzzle implementations and solver documentation, including Simon Tatham's
[Portable Puzzle Collection](https://www.chiark.greenend.org.uk/~sgtatham/puzzles/)
and [source repository](https://git.tartarus.org/?p=simon/puzzles.git),
[Copris puzzle solvers](https://cspsat.gitlab.io/copris-puzzles/),
[QQWing Sudoku](https://qqwing.com/), Jaap Scherphuis'
[Lights Out notes](https://www.jaapsch.net/puzzles/lights.htm), and public
[Nikoli puzzle rules](https://www.nikoli.co.jp/en/puzzles/).

## Built With

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) - Pure-Go SQLite
