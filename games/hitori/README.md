# Hitori

Shade cells to eliminate duplicate numbers in every row and column.

![Hitori gameplay](../vhs/hitori.gif)

## How to Play

The grid starts filled with numbers. Shade some cells black so that three
rules are satisfied:

1. **No duplicates**: No number appears more than once in any row or column among the unshaded (white) cells.
2. **No adjacent shading**: No two shaded cells share an edge (diagonal is fine).
3. **White connectivity**: All unshaded cells must form a single orthogonally connected region.

The puzzle is solved when all three rules hold simultaneously.

## Controls

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Move cursor |
| Mouse left-click | Focus a cell |
| `x` | Shade cell (toggle) |
| `z` | Circle cell as confirmed white (toggle) |
| `Backspace` | Clear cell to unmarked |
| `Ctrl+H` | Toggle full help |
| `Ctrl+R` | Reset puzzle |
| `Escape` | Return to main menu |

## Difficulty bands

| Elo | Grid |
|---|---|
| 0–500 | 5x5 |
| 501–1000 | 6x6 |
| 1001–1500 | 8x8 |
| 1501–2000 | 9x9 |
| 2001–2500 | 10x10 |
| 2501–3000 | 12x12 |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table, then tunes the puzzle within it.
The default is 1800.

## Quick Start

```bash
puzzletea new hitori
puzzletea new hitori --difficulty 600
puzzletea new hitori --difficulty 2400 --with-seed sample-seed
```
