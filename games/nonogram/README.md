# Nonogram

Fill cells to match row and column hints, revealing a hidden pattern.

![Nonogram gameplay](../vhs/nonogram.gif)

## How to Play

Navigate the grid and fill or mark cells based on the numeric hints along
each row and column. The hints tell you how many consecutive filled cells
appear in that line, in order. Hints turn green when a row or column is
correctly satisfied.

- **Filled** cells count toward hint satisfaction.
- **Marked** cells are visual reminders that a cell should stay empty.
- The puzzle is solved when every row and column matches its hints.

## Controls

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Move cursor |
| `z` | Fill cell |
| `x` | Mark cell |
| `Backspace` | Clear cell |
| `Ctrl+R` | Reset puzzle |
| `Ctrl+H` | Toggle full help |
| `Escape` | Return to main menu |

## Difficulty bands

| Elo | Grid | Fill |
|---|---|---|
| 0–300 | 5x5 | ~65% |
| 301–600 | 5x5 | ~50% |
| 601–900 | 5x5 | ~35% |
| 901–1200 | 10x10 | ~67% |
| 1201–1500 | 10x10 | ~52% |
| 1501–1800 | 10x10 | ~37% |
| 1801–2100 | 15x15 | ~69% |
| 2101–2400 | 15x15 | ~54% |
| 2401–2700 | 20x20 | ~71% |
| 2701–3000 | 20x20 | ~56% |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table, then tunes the puzzle within it.
The default is 1600.

## Quick Start

```bash
puzzletea new nonogram
puzzletea new nonogram --difficulty 600
puzzletea new nonogram --difficulty 2400 --with-seed sample-seed
```
