# Memory Card Game

A terminal memory game in Go: flip two cards at a time and find all the matching pairs.

## Features

- Three difficulty levels: Easy (4x4, 8 pairs), Medium (6x6, 18 pairs), Hard (8x8, 32 pairs)
- Shuffled board each game
- Pick cards by row and column, with input validation (out of range, already revealed or matched)
- Non-matching cards stay visible for 2 seconds, then flip back
- Tracks attempts, pairs found and pairs remaining
- Score: 20 points per pair minus 2 points per attempt (never below 0)
- Win screen with the option to play again

## How to run

Requires Go.

```bash
go run .
```

## Credits

Built in Go with my team during the 01 Talent Piscine (Sep–Oct 2026), NextEra Education, Egypt.
