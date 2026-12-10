# Lights Out

Toggle lights in a cross pattern to turn them all off.

![Lights Out gameplay](../vhs/lightsout.gif)

## How to Play

The grid starts with some lights on and some off. Toggling a cell flips
that cell and its four orthogonal neighbors (up, down, left, right). The
goal is to turn every light off.

## Controls

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Move cursor |
| Mouse left-click | Toggle light |
| `Enter` / `Space` | Toggle light |
| `Ctrl+R` | Reset puzzle |
| `Ctrl+H` | Toggle full help |
| `Escape` | Return to main menu |

## Difficulty bands

| Elo | Grid |
|---|---|
| 0–750 | 3x3 |
| 751–1500 | 5x5 |
| 1501–2250 | 7x7 |
| 2251–3000 | 9x9 |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table, then tunes the puzzle within it.
The default is 2000.

## Quick Start

```bash
puzzletea new lights-out
puzzletea new lights-out --difficulty 600
puzzletea new lights-out --difficulty 2400 --with-seed sample-seed
```
