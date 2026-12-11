# Shikaku

Divide the grid into rectangles so each contains exactly one number equal to its area.

![Shikaku gameplay](../vhs/shikaku.gif)

## How to Play

The grid contains numbered clues. Your goal is to partition the entire grid
into non-overlapping rectangles where each rectangle contains exactly one
clue and the clue's value equals the rectangle's area.

1. Navigate to a numbered clue and press `Enter` or `Space` to select it.
2. Press arrow keys to expand the rectangle in each direction.
3. Press `Shift+Arrow` to shrink a side if you overshot.
4. Press `Enter` or `Space` to confirm when the preview is green.
5. Press `Backspace` to cancel a draft or delete a placed rectangle.

## Controls

### Navigation Mode

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Move cursor |
| `Enter` / `Space` | Select clue for expansion |
| `Backspace` | Cancel preview or delete rectangle at cursor |
| `Ctrl+R` | Reset puzzle |
| `Ctrl+H` | Toggle full help |
| `Escape` | Return to main menu |

### Expansion Mode (after selecting a clue)

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Expand rectangle in that direction |
| Shift+Arrow / WASD / HJKL | Shrink rectangle from that side |
| `Enter` / `Space` | Confirm placement (green preview only) |
| `Backspace` | Cancel, discard preview |

## Difficulty bands

| Elo | Grid | Max Rect |
|---|---|---|
| 0–500 | 5x5 | 8 |
| 501–1000 | 6x6 | 8 |
| 1001–1500 | 7x7 | 10 |
| 1501–2000 | 8x8 | 12 |
| 2001–2500 | 10x10 | 15 |
| 2501–3000 | 12x12 | 20 |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table and its nearest neighbor. Each
request builds candidates with rectangle limits from 4 up to Max Rect and
keeps the one whose rating is closest to the target.

A puzzle's rating comes from its grid size and the effort a human solver
needs. A technique solver always applies the easiest technique that makes
progress: a clue with one rectangle left, cells every rectangle of a clue
covers, a cell only one clue can reach, a rectangle that would leave
another clue or cell with no option, and a rectangle that leads to a
contradiction. Harder techniques cost more effort.

The default is 1400.

## Quick Start

```bash
puzzletea new shikaku
puzzletea new shikaku --difficulty 600
puzzletea new shikaku --difficulty 2400 --with-seed sample-seed
```
