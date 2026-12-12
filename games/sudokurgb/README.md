# Sudoku RGB

Sudoku RGB is a 9x9 multiset-constraint puzzle inspired by Ripeto.

## How to Play

Fill every cell with one of three values:

- `1` = `▲`
- `2` = `■`
- `3` = `●`

The goal is for every row, every column, and every 3x3 box to contain the
same multiset:

`{1,1,1,2,2,2,3,3,3}`

Unlike classic Sudoku, repeated values are allowed within a house up to their
quota of three. A conflict appears only when a house contains **more than**
three copies of a value.

## Controls

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Move cursor |
| Mouse left-click | Focus a cell |
| `1` / `2` / `3` | Place `▲` / `■` / `●` |
| `Backspace` | Clear cell |
| `Ctrl+R` | Reset puzzle |
| `Ctrl+H` | Toggle full help |
| `Escape` | Return to main menu |

## Difficulty

Givens fall from 60 at Elo 0 to 24 at Elo 3000.

| Elo | Givens |
|---|---|
| 0 | 60 |
| 600 | 53 |
| 1200 | 46 |
| 1800 | 38 |
| 2400 | 31 |
| 3000 | 24 |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
sets the clue count shown above, and the generator picks the closest of
several nearby clue counts. Puzzles are rated by open cells and by the
techniques a player needs: singles, filling a house's last copies of a
value, quota locks between a box and a line, and contradiction steps. They
are also rated by how many open cells a single or quota fill can settle over
the first 25 steps: fewer ways forward make a puzzle harder, following
Pelánek's "dependency" metric
([Difficulty Rating of Sudoku Puzzles](https://arxiv.org/abs/1403.7373)).
The default is 1800.

## Quick Start

```bash
puzzletea new "sudoku rgb"
puzzletea new "sudoku rgb" --difficulty 600
puzzletea new "sudoku rgb" --difficulty 2400 --with-seed sample-seed
```
