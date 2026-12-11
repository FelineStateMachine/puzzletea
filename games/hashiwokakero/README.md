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
| 0–250 | 7x7 | 3-5 |
| 251–500 | 7x7 | 5-8 |
| 501–750 | 7x7 | 8-11 |
| 751–1000 | 9x9 | 8-11 |
| 1001–1250 | 9x9 | 11-14 |
| 1251–1500 | 9x9 | 14-18 |
| 1501–1750 | 11x11 | 16-21 |
| 1751–2000 | 11x11 | 22-28 |
| 2001–2250 | 11x11 | 30-37 |
| 2251–2500 | 13x13 | 34-42 |
| 2501–2750 | 13x13 | 46-56 |
| 2751–3000 | 13x13 | 62-74 |

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table and its nearest neighbor, builds
candidates from both, and keeps the one that rates closest. The default is
1300.

Each puzzle is rated by solving it the way a person would, always using the
easiest technique that makes progress: complete (an island has all its
bridges, so its other links close; a bridge blocks the ones it crosses),
full (an island needs every bridge it can take), limit (count arithmetic
forces or caps a link), isolation (a link that would close off a group
before every island joins), and last a contradiction probe. The Elo mixes
grid size with log-scaled effort, where harder techniques cost more. A
puzzle the techniques can't finish rates at the top.

## Quick Start

```bash
puzzletea new hashi
puzzletea new hashi --difficulty 600
puzzletea new hashi --difficulty 2400 --with-seed sample-seed
```
