# Command

## Explain it like I'm 5

You write each thing you do on a card, along with how to undo it. To go back, take the top card and do its opposite. To go forward again, put the card back.

*For grown-ups:* cards are command objects, and the piles are the undo and redo stacks.

## Problem

An editor needs undo. Saving a full copy of the document for each keystroke is wasteful, and scattered undo code gets out of step with the edits.

## Solution

Each edit is a value with `Do` and `Undo`. `Delete` remembers what it removed. The editor keeps two stacks, and a new edit clears the redo stack.

## Diagram

```mermaid
stateDiagram-v2
    [*] --> Done: Run
    Done --> Undone: Undo
    Undone --> Done: Redo
    Undone --> [*]: Run a new edit discards it
```

## When to use it

- Undo and redo, macros, or queued and logged operations.

## When not to use it

- Nothing needs to be undone, queued or recorded: call a function.
- Effects that can't be reversed, such as a sent email. Those need compensation.

## In the Go standard library

`exec.Cmd` is a related idea: the operation is a value you build first and run later. It has no undo.

## Run it

```sh
go test -v ./patterns/command
```

## Related

- [Tic-tac-toe](../../problems/tic-tac-toe) has a minimal undo.
- [Saga](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/distributed/saga-orchestration) is undo across services.
