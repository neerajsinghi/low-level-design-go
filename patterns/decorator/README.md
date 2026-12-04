# Decorator

## Explain it like I'm 5

You put a jumper over your shirt, and a raincoat over the jumper. You're still you underneath. Which one goes on first matters.

*For grown-ups:* you are the store, and each layer of clothing is a wrapper with the same interface.

## Problem

Caching, retries and logging are needed around several stores. Adding them inside each one duplicates code, and a subclass for every combination multiplies.

## Solution

Each wrapper takes a `Store` and returns a `Store`. `Wrap` applies a list with the first as the outermost, so a stack reads from the outside in.

## Diagram

```mermaid
flowchart LR
    C["Caller"] --> L["Log"] --> R["Retry"] --> K["Cache"] --> S["Store"]
```

## When to use it

- Cross-cutting behaviour around a small interface.
- Combinations that differ between callers.

## When not to use it

- Wide interfaces: every wrapper has to forward every method.
- When the order is subtle and no test fixes it.

## In the Go standard library

HTTP middleware has this shape, and so do `io.LimitReader`, `io.TeeReader` and `gzip.NewReader`. The example test shows that swapping `Log` and `Retry` changes what gets logged.

## Run it

```sh
go test -v ./patterns/decorator
```

## Related

- [Chain of responsibility](../chain-of-responsibility) stops at the first handler that decides.
- [Retry with backoff](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/reliability/retry-backoff) is a production-minded retry.
