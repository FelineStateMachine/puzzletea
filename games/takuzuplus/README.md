# Takuzu+

Fill the grid with two symbols while obeying the normal Takuzu rules plus fixed relation clues.

## How to Play

Fill every empty cell with either a filled circle (●) or an open circle (○)
so that the grid satisfies the standard Takuzu constraints and the relation
clues placed between neighboring cells.

1. **No triples**: No three consecutive identical symbols in any row or column.
2. **Equal count**: Each row and column must contain exactly half ● and half ○.
3. **Unique lines**: No two rows may be identical; no two columns may be identical.
4. **Relation clues**: `=` means the two cells must match. `x` means they must differ.

Pre-filled cells and relation clues are fixed. The puzzle is solved when every
cell is filled and all four rules are satisfied.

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

| Elo | Grid | Clues | Notes |
|---|---|---|---|
| 0–428 | 6x6 | ~50% | Relation clues heavily support early deduction |
| 429–857 | 8x8 | ~44% | Balanced Takuzu and relation clue logic |
| 858–1286 | 8x8 | ~40% | Mixed deductions across rows, columns, and clues |
| 1287–1714 | 10x10 | ~38% | Uniqueness and clue interactions matter |
| 1715–2143 | 10x10 | ~32% | Longer deduction chains |
| 2144–2572 | 12x12 | ~30% | Sparse givens with tighter clue reading |
| 2573–3000 | 14x14 | ~28% | Largest board and deepest logic |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table, then tunes the puzzle within it.
Puzzles are rated by the techniques a player needs, as in Takuzu, plus
reading `=` and `×` signs. Tuning works as in Takuzu, including the
re-carve when a puzzle needs the wrong technique.
The default is 1600.

## Quick Start

```bash
puzzletea new takuzu-plus
puzzletea new takuzu-plus --difficulty 600
puzzletea new takuzu-plus --difficulty 2400 --with-seed sample-seed
puzzletea new binario+ --difficulty 1200   # alias
```
