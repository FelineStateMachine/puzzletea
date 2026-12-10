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

## Difficulty bands

| Elo | Grid | Words | Directions |
|---|---|---|---|
| 0–1000 | 10x10 | 6 | 3 |
| 1001–2000 | 15x15 | 10 | 6 |
| 2001–3000 | 20x20 | 15 | 8 |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table, then tunes the puzzle within it.
The default is 1500.

## Quick Start

```bash
puzzletea new word-search
puzzletea new word-search --difficulty 600
puzzletea new word-search --difficulty 2400 --with-seed sample-seed
```

## Word list

Puzzle words come from `words_dict.go`. At startup the game drops any word,
or plural of a word, found in `blocklist_ldnoobw_en.txt` (the English
[LDNOOBW](https://github.com/LDNOOBW/List-of-Dirty-Naughty-Obscene-and-Otherwise-Bad-Words)
list, CC BY 4.0) or `blocklist_extra.txt` (project additions). Add new
terms to the extras file.
