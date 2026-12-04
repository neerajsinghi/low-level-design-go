# Tic-Tac-Toe

## Explain it like I'm 5

Two friends put X and O on a grid. Instead of checking the whole board after every turn, you keep a small score beside each line. When a line's score is full, that friend has won.

*For grown-ups:* X adds one to a line's total, O subtracts one, and a total of plus or minus n is a win.

## Requirements

- An n by n board, with X moving first and turns alternating.
- Reject moves that are off the board, on a taken cell, or after the game ends.
- Detect a win or a draw after every move.
- Undo moves.
- People and bots can play in any combination.

Out of scope: networking, time controls, more than two players.

## Class diagram

```mermaid
classDiagram
    class Game {
        +Play(Move) error
        +Undo() error
        +Turn() Mark
        +Winner() Mark
        +Over() bool
        +Legal() Moves
    }
    class Player {
        <<interface>>
        +Next(Game) Move
    }
    Player <|.. FirstFree
    Player <|.. Perfect
    Player ..> Game
```

## Design decisions

- **The game owns the rules.** A player only proposes a move and `Play` decides whether it is legal, so a buggy bot can't cheat.
- **Line totals instead of scans.** Each move changes at most four totals, so the win check is O(1) on any board size.
- **Undo is part of the model.** It gives players a "take back" and gives the search a cheap way to explore without copying the board.

## How this implementation works

- `Turn` is derived from the length of the history, so it can't disagree with the board.
- `Perfect` is minimax with alpha-beta pruning. It plays and undoes moves on the real game.
- Tests check that `Perfect` never loses, and that the O(1) winner always agrees with a full board scan over hundreds of random games.

**Simplification.** `Perfect` searches to the end of the game, which is practical only on 3x3. A larger board needs a depth limit and a heuristic.

## Trade-offs

| Choice | Gain | Cost |
| --- | --- | --- |
| Running totals | O(1) win check | Must be kept in step by `Undo` |
| Bot mutates the shared game | No copying | A bot that forgets to undo corrupts the game |
| Small `Player` interface | Humans, bots and tests fit | No way to report "still thinking" |

## Run it

```sh
go run ./problems/tic-tac-toe/example
go test -race ./problems/tic-tac-toe
```

## Interview follow-ups

- *How do you support connect-four style wins (k in a row)?* Totals no longer work. Count outwards from the last move in four directions, O(k).
- *How do you protect the game from a bad bot?* Pass it a copy.
- *How do you run many games on a server?* One lock or goroutine per game, keyed by game ID.

## Related

- [Command](../../patterns/command) generalises undo and redo.
