# Ripple Effect

Place digits into irregular cages so each cage contains `1..n` exactly once, and matching digits stay outside each other’s ripple distance.

![Ripple Effect gameplay](../vhs/rippleeffect.gif)

## How to Play

Each outlined cage must contain the digits `1..n` exactly once, where `n` is
that cage's size. Matching digits also create a "ripple" that blocks the next
`n-1` cells in the same row and column from containing the same value.

Given cells are fixed. The puzzle is solved when every cell is filled and both
the cage and ripple rules are satisfied.

## Controls

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Move cursor |
| `1`-`9` | Place number |
| `Backspace` / `Delete` | Clear cell |
| `Ctrl+R` | Reset puzzle |
| `Ctrl+H` | Toggle full help |
| `Escape` | Return to main menu |

## Difficulty bands

| Elo | Size | Notes |
|---|---|---|
| 0–600 | 5x5 | Compact cages, singletons given |
| 601–1200 | 6x6 | Compact cages, fewer clues |
| 1201–1800 | 7x7 | Mixed cage shapes with sparser anchors |
| 1801–2400 | 8x8 | Longer cages with sparse anchors and wider scans |
| 2401–3000 | 9x9 | Winding large cages with global ripple deductions |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table, then removes more or fewer clues
until the puzzle grades close to the target. The default is 1500.

A technique solver grades each puzzle, always using the easiest step that
makes progress: naked single, hidden single in a cage, cage subset, ripple
reach (a cell every spot of a cage's value would rule out), and last a
contradiction probe. The weighted step count sets the Elo on a log scale, so
the grade measures the puzzle, not the settings that made it. A puzzle the
solver can't finish rates 3000.

## Quick Start

```bash
puzzletea new ripple-effect
puzzletea new ripple-effect --difficulty 600
puzzletea new ripple-effect --difficulty 2400 --with-seed sample-seed
```
