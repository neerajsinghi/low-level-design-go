# Chain of Responsibility

## Explain it like I'm 5

You ask your sister for a biscuit. If she isn't allowed to decide, she sends you to Dad, and Dad might send you to Mum. The first person who can answer does. If nobody can, the answer isn't yes.

*For grown-ups:* family members are handlers, and not-yes is failing closed with `ErrUnhandled`.

## Problem

Approval rules pile up in one long `if/else`. Reordering them, or using a different set for another country, means editing that block.

## Solution

Each rule is a handler that either decides or passes the request on. A chain is a slice, so policy becomes data: its order is the priority.

## Diagram

```mermaid
flowchart LR
    E["Expense"] --> R{"Receipt policy"}
    R -->|missing| X["Rejected"]
    R -->|pass| T{"Team lead limit"}
    T -->|within| A["Approved"]
    T -->|over| D{"Director limit"}
    D -->|within| A
    D -->|over| U["ErrUnhandled"]
```

## When to use it

- Ordered rules that vary by caller or configuration.
- Any handler may end the process.

## When not to use it

- Every step must always run: use a plain loop or a decorator.
- Exactly one handler applies and a key identifies it: use a map.

## In the Go standard library

HTTP middleware that can reject a request, such as an authentication check, behaves like this.

## Run it

```sh
go test -v ./patterns/chain-of-responsibility
```

## Related

- [Decorator](../decorator)
- [Fallback](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/reliability/fallback) tries the next provider on failure.
