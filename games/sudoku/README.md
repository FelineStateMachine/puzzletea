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

Givens fall from 45 at Elo 0 to 17 at Elo 3000. Each puzzle is capped at the hardest technique its clue count allows.

| Elo | Givens | Hardest technique |
|---|---|---|
| 0 | 45 | Single Candidate / Scanning |
| 600 | 39 | Naked Singles |
| 1200 | 34 | Hidden Pairs / Pointing |
| 1800 | 28 | Box-Line Reduction / Triples |
| 2400 | 23 | X-Wing / Y-Wing |
| 3000 | 17 | Swordfish / XY-Chains |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
sets the clue count shown above.
The default is 1800.

## Quick Start

```bash
puzzletea new sudoku
puzzletea new sudoku --difficulty 600
puzzletea new sudoku --difficulty 2400 --with-seed sample-seed
```
