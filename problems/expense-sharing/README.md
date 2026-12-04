# Expense Sharing

## Explain it like I'm 5

Three friends go on a trip. One pays for the cabin, one for dinner, one for fuel. Instead of everybody paying everybody, you write down who is up and who is down, and then a few payments make it fair.

*For grown-ups:* the notebook is the net balance per person, and the few payments come from `Settle`.

## Requirements

- Record an expense with one payer, split equally, by exact amounts, or by weight or percentage.
- Shares always add up to the total, to the cent.
- Reject a split that doesn't add up, without changing any balance.
- Suggest a short list of payments that settles everyone.

Out of scope: currencies, expense history, several payers on one bill.

## Class diagram

```mermaid
classDiagram
    class Group {
        +Add(payer, total, Splitter) error
        +Pay(Transfer) error
        +Balances() map
        +Settle() Transfers
    }
    class Splitter {
        <<interface>>
        +Split(total) shares
    }
    Group ..> Splitter
    Group ..> Transfer
    Splitter <|.. Equal
    Splitter <|.. Exact
    Splitter <|.. Weighted
```

## Design decisions

- **Store net balances, not pairwise debts.** If A owes B and B owes C the same amount, B drops out by itself.
- **`Splitter` is the extension point**, and `Equal` is just `Weighted` with one part each.
- **The ledger checks its inputs.** `Add` re-sums the shares, so a faulty custom splitter can't create or destroy money.
- **Integer cents with explicit remainders.** Splitting 100 three ways gives 34, 33 and 33.

## How this implementation works

- The sum of all balances is always zero. A concurrency test asserts it.
- `Settle` matches the largest debtor with the largest creditor until nothing is left. Each transfer clears at least one person, so n people need at most n-1 transfers.
- Leftover cents go to the first people listed, so the result doesn't depend on map order.

**Simplification.** balances live in memory. A real product keeps an append-only list of expenses and derives balances from it, so that edits and disputes are possible.

## Trade-offs

| Choice | Gain | Cost |
| --- | --- | --- |
| Net balances | Simple, few transfers | Loses who owed whom for what |
| Greedy settlement | Fast and predictable | Not always the minimum number of transfers |
| First people absorb the remainder | Deterministic | Slightly unfair over many expenses |

## Run it

```sh
go run ./problems/expense-sharing/example
go test -race ./problems/expense-sharing
```

## Interview follow-ups

- *Can you find the true minimum number of transfers?* It is NP-hard in general. For small groups, search for subsets that sum to zero.
- *How do you edit an old expense?* Store expenses as events and apply a reversal plus a new one.
- *How do you make the remainder fair?* Rotate who takes the extra cent.

## Related

- [Parking lot](../parking-lot) uses the same strategy idea for prices.
- [Event sourcing](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/data/event-sourcing) for an editable history.
