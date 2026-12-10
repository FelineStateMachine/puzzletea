# Nurikabe

Build islands from numbered clues while keeping the sea connected.

## How to Play

Each number is an island clue. Mark cells as island or sea until all rules are true:

1. Every island contains exactly one clue.
2. Island size equals clue value.
3. All sea cells are one connected region.
4. No 2x2 sea block is allowed.

Clue cells are fixed and always island cells.
Once every sea cell is marked, any remaining undecided non-sea cells count as
island for completion.

## Controls

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Move cursor |
| `x` | Set sea |
| `z` | Set island |
| `Backspace` | Clear to unknown |
| `Ctrl+R` | Reset puzzle |
| `Ctrl+H` | Toggle full help |
| `Escape` | Return to main menu |

## Mouse

| Action | Effect |
|--------|--------|
| Left click | Move cursor, or set sea on the current cell |
| Left drag | Paint sea from the current cell |
| Right click / drag | Set island cells |

## Difficulty bands

| Elo | Grid |
|---|---|
| 0–600 | 5x5 |
| 601–1200 | 7x7 |
| 1201–1800 | 9x9 |
| 1801–2400 | 11x11 |
| 2401–3000 | 12x12 |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table, then tunes the puzzle within it.
The default is 1400.

## Quick Start

```bash
puzzletea new nurikabe
puzzletea new nurikabe --difficulty 600
puzzletea new nurikabe --difficulty 2400 --with-seed sample-seed
puzzletea new islands --difficulty 1200   # alias
```
