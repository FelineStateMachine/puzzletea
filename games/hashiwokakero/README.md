# Hashiwokakero

Connect islands with bridges to form a single connected group.

![Hashiwokakero gameplay](../vhs/hashiwokakero.gif)

## How to Play

Islands are numbered circles on the grid. Each number indicates how many
bridges must connect to that island. Bridges run horizontally or vertically
between adjacent islands, may not cross, and can be single or double.
The puzzle is solved when every island has exactly the required number of
bridges and all islands are connected.

1. Navigate to an island and press `Enter` or `Space` to select it.
2. Press an arrow key toward an adjacent island to build a bridge.
3. Press the same direction again to upgrade to a double bridge, or a
   third time to remove the bridge.
4. Press `Enter` or `Space` again to deselect.

## Controls

### Navigation Mode

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Jump to nearest island |
| Mouse left-click | Focus a clicked island |
| `Enter` / `Space` | Select island for bridging |
| `Ctrl+R` | Reset puzzle |
| `Ctrl+H` | Toggle full help |
| `Escape` | Return to main menu |

### Bridge Mode (after selecting an island)

| Key | Action |
|-----|--------|
| Arrow keys / WASD / hjkl | Build or cycle bridge in direction |
| `Enter` / `Space` | Deselect island |

## Difficulty bands

| Elo | Grid | Islands |
|---|---|---|
| 0–250 | 7x7 | 8-10 |
| 251–500 | 7x7 | 12-15 |
| 501–750 | 7x7 | 17-20 |
| 751–1000 | 9x9 | 12-16 |
| 1001–1250 | 9x9 | 20-24 |
| 1251–1500 | 9x9 | 28-32 |
| 1501–1750 | 11x11 | 18-24 |
| 1751–2000 | 11x11 | 30-36 |
| 2001–2250 | 11x11 | 42-48 |
| 2251–2500 | 13x13 | 25-34 |
| 2501–2750 | 13x13 | 42-51 |
| 2751–3000 | 13x13 | 59-68 |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table, then tunes the puzzle within it.
The default is 1300.

## Quick Start

```bash
puzzletea new hashi
puzzletea new hashi --difficulty 600
puzzletea new hashi --difficulty 2400 --with-seed sample-seed
```
