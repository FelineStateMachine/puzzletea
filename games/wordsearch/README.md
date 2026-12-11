# Word Search

Find hidden words in a letter grid.

![Word Search gameplay](../vhs/wordsearch.gif)

## How to Play

Words are hidden in the grid horizontally, vertically, and diagonally.
Select the first letter of a word, then navigate to the last letter and
confirm. Found words are highlighted in green and crossed off the word list.
The puzzle is solved when all words are found.

1. Move the cursor to the start of a word and press `Enter` or `Space`.
2. Navigate to the end of the word.
3. Press `Enter` or `Space` to confirm, or `Backspace` to cancel.

## Controls

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Move cursor |
| `Enter` / `Space` | Select start or confirm end |
| `Backspace` | Cancel current selection |
| `Ctrl+R` | Reset puzzle |
| `Ctrl+H` | Toggle full help |
| `Escape` | Return to main menu |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The
default is 1500. Every setting scales smoothly with the Elo:

| Elo | Grid | Words | Word length | Directions |
|---|---|---|---|---|
| 0 | 10x10 | 4 | 3 | left to right only |
| 1500 | 16x16 | 12 | 5-7 | 5 (adds down, diagonals, right to left) |
| 3000 | 20x20 | 20 | 8-10 | all 8 (adds up and up-diagonals) |

The reported Elo rates the finished grid: its size, filler letters, word
count, average word length, and how many words run backward or diagonally.

## Quick Start

```bash
puzzletea new word-search
puzzletea new word-search --difficulty 600
puzzletea new word-search --difficulty 2400 --with-seed sample-seed
```
