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
| 0–600 | 5x5 | 5 |
| 601–1200 | 7x7 | 8 |
| 1201–1800 | 8x8 | 12 |
| 1801–2400 | 10x10 | 15 |
| 2401–3000 | 12x12 | 20 |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table, then tunes the puzzle within it.
The default is 1400.

## Quick Start

```bash
puzzletea new shikaku
puzzletea new shikaku --difficulty 600
puzzletea new shikaku --difficulty 2400 --with-seed sample-seed
```
