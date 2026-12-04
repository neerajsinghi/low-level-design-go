# Parking Lot

## Explain it like I'm 5

A car park has small, medium and big spaces. A helper at the gate finds you a space and gives you a ticket with the time on it. When you leave, another helper looks at the ticket and tells you how much to pay. You can swap either helper without rebuilding the car park.

*For grown-ups:* the first helper is the `Allocator` strategy, the second is the `Pricer` strategy, and the car park is `Lot`.

## Requirements

- Several levels with motorcycle, car and truck spots. A vehicle fits its own size or larger.
- Issue a ticket on entry. Price the stay and free the spot on exit.
- Refuse entry when nothing fits, or when the plate is already inside.
- Several gates work at the same time without handing out one spot twice.
- The allocation rule and the price list can change independently.

Out of scope: payment processing, reservations, electric charging.

## Class diagram

```mermaid
classDiagram
    class Lot {
        +Enter(Vehicle) Ticket
        +Exit(ticketID) Receipt
        +Free() map
    }
    class Allocator {
        <<interface>>
        +Pick(Vehicle, free) int
    }
    class Pricer {
        <<interface>>
        +Price(Size, stay) int64
    }
    Lot --> Allocator
    Lot --> Pricer
    Lot o-- Spot
    Lot o-- Ticket
    Allocator <|.. FirstFit
    Allocator <|.. BestFit
    Pricer <|.. Hourly
```

## Design decisions

- **Strategies for what varies.** Allocation and pricing are the parts a client will ask to change, so they are interfaces. The rest is concrete.
- **Size is a value, not a class hierarchy.** `Motorcycle`, `Car` and `Truck` have no behaviour of their own, so subclasses would add types without adding meaning. Ordering the constants makes "fits" a comparison.
- **The lot owns the lock.** An allocator only looks at free spots. Choosing and taking happen in one critical section, which closes the check-then-act race.
- **Integer cents and an injected clock**, so prices are exact and tests don't sleep.

## How this implementation works

- `Enter` builds the list of free spots, asks the allocator for an index, and records the ticket.
- `BestFit` takes the smallest spot that fits. In the example, `FirstFit` puts a motorcycle in the only truck bay and the truck is turned away. `BestFit` parks all three.
- `Hourly` is free within the grace period. After that it charges every started hour from entry, so 61 minutes costs two hours.
- `Exit` deletes the ticket, so a second use returns `ErrUnknownTicket`.

**Simplification.** `Enter` scans every spot, which is O(n) under one lock. That is fine for thousands of spots. Beyond that, keep a free list or heap per size.

## Trade-offs

| Choice | Gain | Cost |
| --- | --- | --- |
| Strategy interfaces | New rules without editing `Lot` | Two more types to learn |
| One mutex | Obviously correct | Gates take turns |
| Allocator sees all free spots | Any rule is possible | O(n) per entry |

## Run it

```sh
go run ./problems/parking-lot/example
go test -race ./problems/parking-lot
```

## Interview follow-ups

- *How do you find a spot in O(log n)?* Keep a heap of free spots per size, ordered by distance from the gate.
- *How do you price by day of week?* Pass entry and exit times to `Pricer` instead of a duration.
- *What if the lot runs on several servers?* Move the claim into the database with a conditional update on the spot row.

## Related

- [Vending machine](../vending-machine) uses State where this uses Strategy.
- [Reservation hold](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/data/reservation-hold) adds bookings that expire.
