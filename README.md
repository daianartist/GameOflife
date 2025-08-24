# Game of Life (Go) — README

A small, beginner‑friendly implementation of **Conway’s Game of Life** in Go. The program reads a grid from **STDIN**, then simulates the world tick by tick and prints each generation using ASCII symbols.

It stops when either:

- there are **no live cells** left, or
- the grid becomes **stable** (no change between ticks).

---

## Features (matches the code)

- Input grid with `#` (live) and `.` (dead)
- Output grid with `×` (live) and `·` (dead)
- Ticks run automatically with a configurable delay
- `--verbose` shows tick number, grid size, live count, delay
- `--delay-ms` sets the delay between ticks (default **2500 ms**)
- `--help` shows usage info
- `--edges-portal` enables portal edges (wrapping)
-	`--random=WxH` generates random grid of width W and height H
-	`--colored` enables colored output
-	`--footprints` shows visited cells as ∘
- **Stable-state detection**: stops when a generation equals the previous one
- Handles invalid input (wrong size, wrong symbols) with a clear error

---

## Build & Run

From the project root (where `main.go` is):

```bash
# Run directly
go run main.go [flags]
---

## Input Format (STDIN)

First line: two integers — **height width** (minimum `3 3`). Then **height** lines with exactly **width** characters each:

- `#` — live cell (will be printed as `×`)
- `.` — dead cell (will be printed as `·`)

Example input:

```text
4 4
....
.#..
.##.
....
```

---

## Flags

All flags are optional.

- `--help`

  - Show usage and exit.

- `--verbose`

  - Print tick info at the top of each generation:
    - `Tick:` current tick number
    - `Grid Size:` H×W
    - `Live Cells:` number of `#` in the internal grid
    - `Delay:` milliseconds between ticks

- `--delay-ms=<N>`

  - Set the delay (in milliseconds) between generations.
  - Default: `2500` (2.5 seconds)
  - Must be a non‑negative integer.

**Invalid/unknown extra arguments** after flags cause:

```
Error: invalid arguments. Use --help for usage.
```

---

## Output Symbols

- `×` — live cell (printed for `#`)
- `·` — dead cell (printed for `.`)

Each generation is printed as a rectangle of these symbols separated by spaces.

---

## When Does It Stop?

The simulation ends when **either** condition becomes true:

1. **All cells are dead** (no `#` remain), or
2. **Stable state**: the **next** generation is **identical** to the current one.

A message is printed:

- `Game Over! All cells are dead.`
- `Game Over! No change in grid (stable state).`

---

## Examples

### 1) Basic run

```bash
$ go run main.go
4 4
....
.#..
.##.
....
```

Output (first generations):

```
· · · ·
· × · ·
· × × ·
· · · ·

· · · ·
· × × ·
· × × ·
· · · ·
```

This pattern stabilizes; you will see the final message:

```
Game Over! No change in grid (stable state).
```

### 2) Verbose mode with faster ticks

```bash
$ go run main.go --verbose --delay-ms=500
6 6
......
..##..
.##...
..##..
..##..
......
```

Sample header before each generation:

```
Tick: 1
Grid Size: 6x6
Live Cells: 8
Delay: 500ms
```

Grid then follows.

---

## Error Handling

- **Too small grid** (`h < 3` or `w < 3`):
  ```
  Error: invalid input.
  ```
- **Row length mismatch** (any row not exactly `w` chars):
  ```
  Error: invalid input.
  ```
- **Bad symbols** (not `.` or `#`):
  ```
  Error: invalid input.
  ```
- **Bad numbers / unreadable** size line:
  ```
  Error: invalid input.
  ```
- **Unknown extra args after flags**:
  ```
  Error: invalid arguments. Use --help for usage.
  ```

---

## Tips for Testing

- Try small boards like `3 3` to see quick endings.
- Try classic patterns:
  - **Blinker** (period‑2 oscillator):
    ```
    5 5
    .....
    ..#..
    ..#..
    ..#..
    .....
    ```
  - **Block** (stable):
    ```
    4 4
    ....
    .##.
    .##.
    ....
    ```

---
# GameOflife
