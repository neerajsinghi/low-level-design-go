# Low Level Design in Go

[![CI](https://github.com/neerajsinghi/low-level-design-go/actions/workflows/ci.yml/badge.svg)](https://github.com/neerajsinghi/low-level-design-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/neerajsinghi/low-level-design-go.svg)](https://pkg.go.dev/github.com/neerajsinghi/low-level-design-go)

**8 classic low level design problems, 8 object design patterns and SOLID, each as small, tested Go code.**

Most low level design material is a class diagram translated from Java. This repo is written for Go: small interfaces, values before hierarchies, explicit errors, and tests that run under the race detector.

- **Standard library only.** `go test ./...` is all you need.
- **Deterministic.** Time is injected or advanced by hand, and random tests use fixed seeds.
- **Explained simply first.** Every page opens with "Explain it like I'm 5".
- **Decisions, not just diagrams.** Each problem says why the design looks this way, what it costs, and what an interviewer is likely to ask next.

## Quickstart

```bash
git clone https://github.com/neerajsinghi/low-level-design-go
cd low-level-design-go

go run ./problems/parking-lot/example   # see one allocation rule turn a truck away
go run ./problems/elevator/example      # compare two dispatchers
go test -race ./...                     # run everything
```

Requires Go 1.23 or later.

## Start here

- [The low level design interview](guide): a 45 minute plan, a pattern picker and a concurrency checklist
- [SOLID in Go](principles/solid)

## Problems

| Problem | What it teaches |
| --- | --- |
| [Parking lot](problems/parking-lot) | Strategy, atomic claim |
| [Elevator](problems/elevator) | Separating dispatch from scheduling |
| [Vending machine](problems/vending-machine) | State, change-making with limited coins |
| [Expense sharing](problems/expense-sharing) | Invariants, integer money |
| [Tic-tac-toe](problems/tic-tac-toe) | Rules apart from players, O(1) win check, minimax |
| [Meeting scheduler](problems/meeting-scheduler) | Intervals and binary search |
| [In-memory file system](problems/in-memory-filesystem) | Composite, precise errors |
| [Task scheduler](problems/task-scheduler) | Heaps, concurrency, testable time |

## Patterns

[Functional options](patterns/functional-options) ·
[Factory registry](patterns/factory-registry) ·
[Adapter](patterns/adapter) ·
[Decorator](patterns/decorator) ·
[Observer](patterns/observer) ·
[Command](patterns/command) ·
[Chain of responsibility](patterns/chain-of-responsibility) ·
[Iterator](patterns/iterator)

Strategy, State and Composite are taught inside the problems. See the [pattern index](patterns).

## Layout

```
guide/                     how to run the interview
principles/solid/          the five principles on one domain
patterns/<pattern>/        README, implementation, tests with a checked Example
problems/<problem>/
├── README.md              requirements, diagram, decisions, trade-offs, follow-ups
├── <pkg>.go               the implementation
├── <pkg>_test.go          tests, race-safe
└── example/main.go        a runnable demonstration
```

Package names are the folder name without hyphens.

## Companion repos

- [high-level-design-go](https://github.com/neerajsinghi/high-level-design-go): end-to-end system designs
- [system-design-patterns-go](https://github.com/neerajsinghi/system-design-patterns-go): the distributed building blocks
- [dsa-interview-go](https://github.com/neerajsinghi/dsa-interview-go): data structures and algorithms

## Using the code

The code is written to be read. It is tested but deliberately small, and each problem's README says what a production version would need.

## Contributing

Issues and pull requests are welcome. Please keep the same layout, stick to the standard library, and make sure `gofmt`, `go vet` and `go test -race ./...` pass.

## License

[MIT](LICENSE) © 2026 Neeraj Singhi
