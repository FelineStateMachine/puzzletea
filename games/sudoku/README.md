# Sudoku

Classic 9x9 number placement puzzle.

![Sudoku gameplay](../vhs/sudoku.gif)

## How to Play

Fill every empty cell with a digit from 1 to 9 so that each row, each
column, and each 3x3 box contains every digit exactly once. Pre-filled
cells (shown in bold) cannot be changed. Conflicting cells are highlighted
in red.

## Controls

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Move cursor |
| Mouse left-click | Focus a cell |
| `1`-`9` | Fill cell with digit |
| `Backspace` | Clear cell |
| `Ctrl+R` | Reset puzzle |
| `Ctrl+H` | Toggle full help |
| `Escape` | Return to main menu |

## Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The generator
removes clues one at a time and keeps the puzzle whose rated Elo lands closest
to the target. The rating weighs three things:

- how many cells are empty,
- the hardest technique a logical solve needs (singles up to X-Wing, then search),
- how many open cells a single can fill during the first 25 steps. Fewer ways
  forward make a puzzle harder, following Pelánek's "dependency" metric
  ([Difficulty Rating of Sudoku Puzzles](https://arxiv.org/abs/1403.7373)),
  which predicts solving time far better than the clue count alone.

Harder targets allow harder techniques: hidden singles only near Elo 0, up to
X-Wing around Elo 2400, and puzzles that need search near Elo 3000.

The default is 1800.

## Quick Start

```bash
puzzletea new sudoku
puzzletea new sudoku --difficulty 600
puzzletea new sudoku --difficulty 2400 --with-seed sample-seed
```
