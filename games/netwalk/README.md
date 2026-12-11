# Netwalk

Rotate network tiles until every active connection reaches the server in one loop-free tree.

![Netwalk gameplay](../vhs/netwalk.gif)

## Elo Difficulty

Difficulty is an Elo from `0` to `3000`, set with `--difficulty`. The Elo
picks a row of the difficulty bands table, then sets how full the board is
within that row's fill range. The default is 1500.

The reported Elo comes from the finished puzzle, not the settings. It counts
the tile orientations still open once the board edge and empty cells rule
some out, how many rounds of neighbor-by-neighbor reasoning it takes to fix
tiles, and how many tiles that reasoning leaves unsettled. A puzzle whose
tiles each fit only one way rates `0`.

## Quick Start

```bash
puzzletea new netwalk
puzzletea new netwalk --difficulty 600
puzzletea new netwalk --difficulty 2400 --with-seed sample-seed
```

## Rules

- Every active tile contains a fixed connector pattern that can only be rotated.
- All connectors must match neighboring connectors exactly.
- No connector may point off the board or into an empty cell.
- The final network must be a single connected tree rooted at the server.

## Controls

| Key | Action |
|-----|--------|
| `Arrows` / `wasd` / `hjkl` | Move cursor |
| `Space` | Rotate clockwise |
| `Backspace` | Rotate counter-clockwise |
| `Enter` | Toggle lock |

## Difficulty bands

| Elo | Board | Fill | Notes |
|---|---|---|---|
| 0–600 | 5x5 | 12–54% | Small starter tree |
| 601–1200 | 7x7 | 35–67% | Moderate branch count |
| 1201–1800 | 9x9 | 45–73% | More global interaction |
| 1801–2400 | 11x11 | 47–74% | Longer branch chains |
| 2401–3000 | 13x13 | 61–90% | Largest network |
