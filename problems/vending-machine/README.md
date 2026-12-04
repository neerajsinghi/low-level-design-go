# Vending Machine

## Explain it like I'm 5

A vending machine has moods. When it's waiting, it only listens to "I want this one". When you've chosen, it only listens to coins or "never mind". If it can't give you the right change, it hands your coins back and keeps the snack.

*For grown-ups:* moods are states, and each state is a type that knows which actions are allowed.

## Requirements

- Select a product, insert coins, receive the product and change.
- Cancel at any time before paying and get the coins back.
- Refuse unknown or sold-out products, unknown coins, and money with no selection.
- If exact change is impossible, refund and keep the stock.

Out of scope: card payments, restocking, telemetry.

## Class diagram

```mermaid
stateDiagram-v2
    [*] --> Idle
    Idle --> Collecting: Select a product in stock
    Collecting --> Collecting: Insert, price not covered
    Collecting --> Idle: Insert, price covered, dispense
    Collecting --> Idle: Insert, no change possible, refund
    Collecting --> Idle: Cancel, refund
```

## Design decisions

- **State pattern instead of a status field.** With a field, every method needs a switch, and a new state means editing them all. Here an illegal action is answered by the state itself.
- **Inserted coins live in the `collecting` state.** Leaving the state discards the whole object, so coins can't leak into the next customer's purchase.
- **Change is dynamic programming, not greedy.** To give 30 from one 25 and three 10s, greedy takes the 25 and gets stuck.

## How this implementation works

- `Machine` holds a lock and forwards each call to its current state.
- The customer's coins join the pool before change is worked out, so they can be used as change.
- `makeChange` finds the fewest coins from a limited supply, or reports that it is impossible.
- A rejected coin is returned in `Result.Coins` along with the error.

**Simplification.** dispensing always succeeds. A real machine has to handle a jammed motor, which needs a `dispensing` state that can refund.

## Trade-offs

| Choice | Gain | Cost |
| --- | --- | --- |
| State types | Legal actions are visible in one place per state | More types than a two-state switch needs |
| Exact change search | Never refuses when change is possible | O(amount x coins) work per sale |
| Refund on no change | Customer never loses money | A lost sale |

## Run it

```sh
go run ./problems/vending-machine/example
go test -race ./problems/vending-machine
```

## Interview follow-ups

- *How do you warn "exact change only"?* Before the sale, check whether change can be made for likely overpayments.
- *When is a switch better?* With two states and one or two actions, a switch is shorter and just as clear.
- *How do you survive a power cut?* Write each transition to a log before acting on it.

## Related

- [Command](../../patterns/command) is another way to turn behaviour into objects.
- [Write-ahead log](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/data/write-ahead-log) for the power-cut follow-up.
