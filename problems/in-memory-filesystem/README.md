# In-Memory File System

## Explain it like I'm 5

A box can hold toys, and it can also hold smaller boxes. To count every toy you ask each thing inside "how many are you?". A toy says one, and a box asks the things inside it.

*For grown-ups:* toys are files, boxes are directories, and asking both the same question is the Composite pattern.

## Requirements

- Create directories, and write, read, list, move and remove by absolute path.
- Report the size of a file or a whole subtree.
- Give precise errors: not found, exists, not a directory, is a directory, not empty.
- Never move a directory inside itself.
- Safe for concurrent use.

Out of scope: permissions, links, partial reads and writes.

## Class diagram

```mermaid
classDiagram
    class FS {
        +Mkdir(path) error
        +Write(path, data) error
        +Read(path) data
        +List(path) names
        +Move(from, to) error
        +Remove(path, recursive) error
        +Size(path) int
        +Walk(path, fn) error
    }
    class node {
        <<interface>>
        size() int
        walk(path, fn)
    }
    FS --> dir
    node <|.. file
    node <|.. dir
    dir o-- node
```

## Design decisions

- **Composite.** `size` and `walk` are on both types, so callers don't check which one they have.
- **Only shared behaviour goes on the interface.** Listing a file makes no sense, so it isn't on `node`. `FS` checks the type where the difference is real.
- **Reject `..` instead of resolving it.** Every path then has one meaning, which keeps the self-move check simple.
- **Copy at the boundary.** `Write` and `Read` copy the bytes, so callers can't change a stored file by accident.

## How this implementation works

- `parent` resolves everything except the last element and is shared by each operation that changes the tree.
- `Move` compares paths element by element, so `/a` can move to `/abc` but not to `/a/b/c`.
- Each error-path test also checks that the failed call left the tree unchanged.

**Simplification.** one lock covers the whole tree, and sizes are recomputed on each call. Caching a size per directory makes reads O(depth), and every write then updates its ancestors.

## Trade-offs

| Choice | Gain | Cost |
| --- | --- | --- |
| One `RWMutex` | Moves are trivially atomic | Writers block everyone |
| Sizes computed on demand | Never stale | O(n) for a subtree |
| Children in a map | O(1) lookup | Sorting on each `List` |

## Run it

```sh
go run ./problems/in-memory-filesystem/example
go test -race ./problems/in-memory-filesystem
```

## Interview follow-ups

- *How would you lock per directory?* Lock from the root downwards in a fixed order. `Move` needs two directories, so it must order them to avoid deadlock.
- *How do you add search by size or extension?* Build it on `Walk`.
- *How do you add quotas?* Cache sizes, then check the ancestors before a write.

## Related

- [Iterator](../../patterns/iterator) is an alternative to the `Walk` callback.
