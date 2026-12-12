# Takuzu

Fill the grid with two symbols following three simple rules.

![Takuzu gameplay](../vhs/takuzu.gif)

## How to Play

Fill every empty cell with either a filled circle (●) or an open circle (○)
so that the grid satisfies three rules:

1. **No triple**: No three consecutive identical symbols in any row or column.
2. **Equal count**: Each row and column must contain exactly N/2 of each symbol.
3. **Unique lines**: No two rows may be identical; no two columns may be identical.

Pre-filled cells (shown in bold) cannot be changed. The puzzle is solved when
every cell is filled and all three rules are satisfied.

## Controls

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Move cursor |
| Mouse left-click | Move to a cell, or cycle the current editable cell |
| `z` / `0` | Place ● |
| `x` / `1` | Place ○ |
| `Backspace` | Clear cell |
| `Ctrl+R` | Reset puzzle |
| `Ctrl+H` | Toggle full help |
| `Escape` | Return to main menu |

## Difficulty bands

| Elo | Grid | Clues | Techniques Required |
|---|---|---|---|
| 0–428 | 6x6 | ~50% | Doubles and sandwich patterns |
| 429–857 | 8x8 | ~44% | Counting required |
| 858–1286 | 8x8 | ~40% | Moderate deduction |
| 1287–1714 | 10x10 | ~38% | Uniqueness rule needed |
| 1715–2143 | 10x10 | ~32% | Long deduction chains |
| 2144–2572 | 12x12 | ~30% | Deep logic required |
| 2573–3000 | 14x14 | ~28% | Maximum challenge |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table, then tunes the puzzle within it.
Puzzles are rated by the techniques a player needs: pairs, sandwiches,
balance counting, line analysis, the duplicate-line rule and, at the top,
contradiction steps.
When tuning clue by clue misses because the puzzle needs the wrong
technique, the generator carves the same solution again, keeping only
removals the logic solver can finish with techniques one step easier (or
harder), and keeps the point of that carve closest to the target.
The default is 1600.

## Quick Start

```bash
puzzletea new takuzu
puzzletea new takuzu --difficulty 600
puzzletea new takuzu --difficulty 2400 --with-seed sample-seed
puzzletea new binairo --difficulty 1200   # alias
```
