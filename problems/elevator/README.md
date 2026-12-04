# Elevator

## Explain it like I'm 5

An elevator doesn't run up and down for each person in the order they pressed. It goes up and lets everyone off along the way, then comes back down. When you press the button in the hall, someone decides which elevator should come to you.

*For grown-ups:* going one way until nothing is left ahead is the LOOK algorithm, and the someone is the `Dispatcher` strategy.

## Requirements

- Several cars share one set of hall buttons (up and down on each floor).
- Passengers choose floors inside a car.
- A car must not reverse while someone ahead still needs it.
- A car going up passes a caller who wants to go down, unless it is turning round there.
- The rule for assigning cars can be replaced.

Out of scope: door timing, weight limits, emergency modes.

## Class diagram

```mermaid
classDiagram
    class Bank {
        +Call(floor, Direction) int
        +Select(car, floor) error
        +Step() Stops
        +Pending() int
    }
    class Car {
        +Floor int
        +Dir Direction
        +Pending() int
    }
    class Dispatcher {
        <<interface>>
        +Choose(cars, floor, Direction) int
    }
    Bank o-- Car
    Bank --> Dispatcher
    Dispatcher <|.. Nearest
    Dispatcher <|.. RoundRobin
```

## Design decisions

- **Two decisions, kept apart.** *Which car* answers is dispatching. *In what order* a car stops is scheduling. Mixing them is the usual way this problem becomes unmanageable.
- **Three sets per car.** Cabin requests stop the car in any direction. Up and down hall calls only count when the car is heading that way.
- **Time is a method call.** `Step` advances one tick, so there are no goroutines or sleeps and every test is repeatable.

## How this implementation works

- On each tick a car either opens its doors or moves one floor.
- `Car.open` settles the direction first: continue if there is work ahead, else serve the hall call here, else turn round.
- `Nearest` prefers idle cars and cars already coming the right way, then distance. The example measures an average wait of 7.1 ticks, against 8.1 for `RoundRobin`.
- Pressing a lit hall button returns the car already assigned.
- A randomized test checks that requests always drain once new presses stop.

**Simplification.** a call is assigned once and never moved, even if another car becomes a better choice. `Bank` expects one control loop and has no lock.

## Trade-offs

| Choice | Gain | Cost |
| --- | --- | --- |
| LOOK | No starvation from nearby requests, short travel | Floors at the ends wait longer than the middle |
| Assign immediately | Simple, and the lobby can display the car | Can't react to later traffic |
| Nearest car | Short waits in light traffic | Cars bunch together at peak |

## Run it

```sh
go run ./problems/elevator/example
go test -race ./problems/elevator
```

## Interview follow-ups

- *How would you handle the morning peak?* Send idle cars back to the lobby with a different dispatcher.
- *Why not first come, first served?* Requests for 7, 2 and 5 from the ground would travel 15 floors instead of 7.
- *How do you make it concurrent?* Keep the single loop and send button presses to it over a channel.

## Related

- [Parking lot](../parking-lot) also isolates its allocation rule as a strategy.
- [Task scheduler](../task-scheduler) orders work by time instead of position.
