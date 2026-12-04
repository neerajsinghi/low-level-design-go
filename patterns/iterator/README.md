# Iterator

## Explain it like I'm 5

You're reading a comic that comes in parts. You turn the pages one by one, and someone fetches the next part only when you reach the end. If you stop reading, nobody fetches any more.

*For grown-ups:* the comic is a paged API, and the fetcher is hidden inside `All`.

## Problem

Every caller of a paged API repeats the cursor loop, and some get it wrong: stopping at an empty page, or fetching everything to use two items.

## Solution

`All` returns an `iter.Seq2` that fetches lazily. Callers write an ordinary `for range` loop, and `break` stops the fetching.

## Diagram

```mermaid
sequenceDiagram
    participant C as Caller
    participant I as All
    participant A as API
    C->>I: next
    I->>A: fetch first page
    A-->>I: items and cursor
    I-->>C: item
    C->>I: break
    Note over I,A: no further fetch
```

## When to use it

- Paged, streamed or tree-shaped data.
- Callers who may stop early.

## When not to use it

- A small slice already in memory: return the slice.

## In the Go standard library

`slices.Values`, `maps.Keys` and the `iter` package (Go 1.23). `bufio.Scanner` is the older pull style.

## Run it

```sh
go test -v ./patterns/iterator
```

## Related

- [Cursor pagination](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/architecture/cursor-pagination) is the server side.
- [In-memory file system](../../problems/in-memory-filesystem) uses a callback instead.
