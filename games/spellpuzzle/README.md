# Spell Puzzle

Connect letters from a fixed bank to reveal board words in a crossword layout.
Valid extra words are counted as bonus words.

## How to Play

Build a word from the allowed letters. If the word is on the board, it reveals
in the crossword. If it is a valid TWL06 word but not on the board, it counts
as a bonus word instead.

## Controls

| Key | Action |
|-----|--------|
| `A-Z` | Type letters from the active bank |
| `1` | Shuffle the visible bank order |
| `Enter` | Submit the active word |
| `Backspace` | Delete the last letter |
| Mouse drag | Build and submit a word from the bank |

## Difficulty bands

| Elo | Bank Letters | Board Words | Bonus Minimum |
|---|---|---|---|
| 0–750 | 6 | 4 | 3 |
| 751–1500 | 7 | 6 | 4 |
| 1501–2250 | 8 | 8 | 6 |
| 2251–3000 | 9 | 9 | 8 |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table, then tunes the puzzle within it.
The default is 1500.

## Quick Start

```bash
puzzletea new spell-puzzle
puzzletea new spell-puzzle --difficulty 600
puzzletea new spell-puzzle --difficulty 2400 --with-seed sample-seed
```
