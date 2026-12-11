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

| Elo | Bank Letters | Board Words | Bonus Words |
|---|---|---|---|
| 0–599 | 5 | 3–5 | 0–10 |
| 600–1199 | 6 | 3–6 | 4–20 |
| 1200–1799 | 7 | 4–7 | 10–50 |
| 1800–2399 | 8 | 5–8 | 30–120 |
| 2400–3000 | 9 | 6–9 | 80–400 |

Bonus words are the extra words the bank spells beyond the board, so a bank
with few of them is easier to read.

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table. Its position inside the row picks
the board word count and a window of allowed bonus words, moving from the
row's low end to its high end. Several candidates are generated and the one
whose rating is closest to the target is kept. Every board has exactly one
way to fill it with words the bank spells. The rating weighs bank size, board
words, crossings, average board word length and the bonus word count (on a
log scale). The default is 1500.

## Quick Start

```bash
puzzletea new spell-puzzle
puzzletea new spell-puzzle --difficulty 600
puzzletea new spell-puzzle --difficulty 2400 --with-seed sample-seed
```
