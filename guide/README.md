# The low level design interview

A way to spend 45 minutes so that you finish with code that runs.

## Timeline

| Minutes | Step | You should end up with |
| --- | --- | --- |
| 0-5 | **Requirements** | 4 to 6 bullet points, and an explicit out-of-scope list |
| 5-10 | **Entities and API** | Nouns as types, verbs as methods, and the signatures of the main calls |
| 10-15 | **What varies, what must hold** | One or two interfaces, and the invariants in words |
| 15-35 | **Code the main path** | One complete flow, including its errors |
| 35-40 | **Test it** | A happy path, a refusal and an edge case |
| 40-45 | **Extend it** | How a new requirement would fit |

## Questions worth asking first

- Who calls this: one thread or many?
- What is most likely to change? That is where an interface belongs.
- What must never happen? Two cars in one spot, or money that disappears. Those are the invariants.
- Does it need to survive a restart? Usually not, but ask.
- How big is n? It decides between a scan and an index.

## From words to types

1. Underline the nouns. Drop any that have no data or behaviour of their own.
2. Give each verb to the type that owns the data it changes.
3. Write the invariant next to the type that protects it, and keep its fields unexported.
4. Prefer a value to a type hierarchy. `Size` is a constant, not three structs.
5. Add an interface when there are two implementations, or when a test needs one.

## Which pattern?

| You hear | Consider |
| --- | --- |
| "We may change how it is calculated or chosen" | Strategy: [parking lot](../problems/parking-lot) |
| "What you can do depends on what stage it's in" | State: [vending machine](../problems/vending-machine) |
| "Things that contain things" | Composite: [file system](../problems/in-memory-filesystem) |
| "Undo", "replay" | [Command](../patterns/command) |
| "When X happens, also do Y and Z" | [Observer](../patterns/observer) |
| "Rules checked in order" | [Chain of responsibility](../patterns/chain-of-responsibility) |
| "Add logging, caching or retries" | [Decorator](../patterns/decorator) |
| "We use a vendor for that" | [Adapter](../patterns/adapter) |
| "Chosen in the config file" | [Factory registry](../patterns/factory-registry) |
| "Lots of optional settings" | [Functional options](../patterns/functional-options) |

Name a pattern only after you have described the problem it solves.

## Concurrency checklist

- Find each check-then-act pair and put it under one lock.
- Start with one mutex. Say how you would split it, and don't split it yet.
- Never call unknown code, such as a listener or a hook, while holding a lock.
- Every goroutine needs a way to stop and something that waits for it.
- Run the tests with `-race`.

## Go details interviewers notice

- Money in integer cents, never `float64`.
- Sentinel errors that callers can test with `errors.Is`.
- An injected `now func() time.Time` instead of sleeping in tests.
- Returning copies of slices and maps that a lock protects.
- Small interfaces, declared where they are used.

## Common ways to lose the round

- Drawing classes for 30 minutes and writing no code.
- A pattern for every noun.
- Public fields that let callers break the invariants.
- No error paths.
- Solving extensions nobody asked for before the main path works.

## Practice order

1. [Tic-tac-toe](../problems/tic-tac-toe) and [parking lot](../problems/parking-lot): entities and one interface.
2. [Expense sharing](../problems/expense-sharing) and [meeting scheduler](../problems/meeting-scheduler): invariants.
3. [Vending machine](../problems/vending-machine) and [file system](../problems/in-memory-filesystem): State and Composite.
4. [Elevator](../problems/elevator) and [task scheduler](../problems/task-scheduler): algorithms, time and concurrency.

Read the requirements, close the page, set a 45 minute timer, and compare afterwards.
