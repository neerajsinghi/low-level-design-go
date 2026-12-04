# Object design patterns in Go

Each pattern is a small package whose `Example` function is its demonstration: `go test` runs it and checks the output.

| Pattern | Problem it solves | Key trade-off |
| --- | --- | --- |
| [Functional options](functional-options) | Constructors with many optional settings | Readable calls, but more code than a config struct |
| [Factory registry](factory-registry) | Choosing an implementation by name | No central switch, but errors move to run time |
| [Adapter](adapter) | A third-party API that doesn't fit | Isolates the vendor, but adds a layer |
| [Decorator](decorator) | Adding caching, retries or logging around an interface | Composable, but order matters |
| [Observer](observer) | Reacting to events without coupling | Easy to extend, but control flow is harder to trace |
| [Command](command) | Undo, redo and recorded operations | Cheap history, but every edit needs an inverse |
| [Chain of responsibility](chain-of-responsibility) | Ordered rules where the first decision wins | Policy as data, but a request may reach the end undecided |
| [Iterator](iterator) | Walking data without exposing storage | Lazy and tidy, but errors arrive mid-loop |

Three more patterns are shown inside a full problem, where their purpose is clearer:

| Pattern | Where |
| --- | --- |
| Strategy | [Parking lot](../problems/parking-lot), [elevator](../problems/elevator), [expense sharing](../problems/expense-sharing) |
| State | [Vending machine](../problems/vending-machine) |
| Composite | [In-memory file system](../problems/in-memory-filesystem) |

**What about Singleton?** It has no package here on purpose. Pass the dependency in. When something really must be created once, `sync.OnceValue` does it.
