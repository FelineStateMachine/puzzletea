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
picks a row of the difficulty bands table, then tunes the puzzle within it.
The default is 1300.

## Quick Start

```bash
puzzletea new fillomino
puzzletea new fillomino --difficulty 600
puzzletea new fillomino --difficulty 2400 --with-seed sample-seed
```
