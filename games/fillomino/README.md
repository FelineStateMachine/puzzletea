# Fillomino

Grow orthogonally connected regions until each region contains exactly the number written in its cells.

![Fillomino gameplay](../vhs/fillomino.gif)

## How to Play

Each number belongs to a region whose area must match that number.
Grow and merge regions until every filled cell belongs to a valid orthogonally
connected group.

1. Every region must be orthogonally connected.
2. A region's area must equal the number written in its cells.
3. Regions with the same number may not touch orthogonally.
4. Given cells are fixed and cannot be changed.

## Controls

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Move cursor |
| Mouse left-click | Focus a cell |
| `1`-`9` | Place number |
| `Backspace` / `Delete` | Clear cell |
| `Ctrl+R` | Reset puzzle |
| `Ctrl+H` | Toggle full help |
| `Escape` | Return to main menu |

## Difficulty bands

| Elo | Size | Notes |
|---|---|---|
| 0–600 | 5x5 | Fast intro board |
| 601–1200 | 6x6 | Gentle deduction |
| 1201–1800 | 8x8 | Balanced board |
| 1801–2400 | 10x10 | Longer chains |
| 2401–3000 | 12x12 | Broad region planning |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table. The generator carves a solved grid
into random polyominoes, growing each region from a seed cell and then merging
or splitting any two touching regions of the same size, then removes clues one at a time, keeping the puzzle unique, and rates the
puzzle as it goes. It stops at the first puzzle within 20 Elo of the target.
If no grid gets there, it takes the closest puzzle and climbs one clue at a
time, restoring a clue to make it easier or removing one to make it harder. The default is 1300.

A puzzle's rating comes from how much reasoning a human-style solver needs to
finish it. The solver always uses the easiest rule that makes progress: rule
out a finished region's number next to it, fill a cell with one possible
number, extend a region through its only exit, rule out a number that would
merge regions past their size, rule out a number whose region can't grow big
enough, fill a cell every growth path of a region must pass through, and,
last, rule out a number that leads to a broken rule. Later rules cost more
effort, and the Elo is the log of the total effort, so grid size matters only
through the work it takes.

## Quick Start

```bash
puzzletea new fillomino
puzzletea new fillomino --difficulty 600
puzzletea new fillomino --difficulty 2400 --with-seed sample-seed
```
