# Meeting Scheduler

## Explain it like I'm 5

Every room has a strip of paper showing when it's busy. To book, you look for a gap on the strip. You try the smallest room first, so two people don't take the big hall.

*For grown-ups:* strips are sorted booking lists, and looking for a gap is a binary search.

## Requirements

- Book a room for a number of people and a time slot, choosing the smallest room that is free and fits.
- Back-to-back meetings don't conflict.
- Cancel a booking.
- Find the next free slot of a given length in a window.
- Never double-book, even with concurrent requests.

Out of scope: recurring meetings, people's calendars, time zones beyond what `time.Time` gives.

## Class diagram

```mermaid
classDiagram
    class Scheduler {
        +Book(title, people, Slot) Booking
        +Cancel(id) error
        +NextFree(people, length, window) Slot
        +Agenda(room) Bookings
    }
    class calendar {
        -find(Slot) position
    }
    Scheduler o-- calendar
    calendar --> Room
    calendar o-- Booking
    Booking --> Slot
```

## Design decisions

- **Half-open slots.** With `[Start, End)`, 9:00-10:00 and 10:00-11:00 simply don't overlap and no special case is needed.
- **The invariant does the work.** Bookings in a room are sorted and never overlap, so they are sorted by end time too. Only the first booking ending after the new start can conflict.
- **No strategy interface yet.** "Smallest room that fits" is the only rule asked for. Add an interface when a second rule appears.

## How this implementation works

- `find` returns both the insert position and whether the slot is free there.
- `NextFree` jumps straight to the end of whatever conflicts instead of trying every minute.
- `NextFree` doesn't reserve, so a following `Book` may still fail.
- A test runs 8 goroutines booking and cancelling, then checks that no two bookings overlap.

**Simplification.** `Cancel` scans every room. Add a map from booking ID to room when that matters. One lock covers all rooms.

## Trade-offs

| Choice | Gain | Cost |
| --- | --- | --- |
| Sorted slice | O(log n) conflict check, easy to read | O(n) insert in the middle |
| One lock | A booking can consider every room atomically | Rooms don't book in parallel |
| Smallest fit | Large rooms stay available | Big rooms may sit empty |

## Run it

```sh
go run ./problems/meeting-scheduler/example
go test -race ./problems/meeting-scheduler
```

## Interview follow-ups

- *How do you add recurring meetings?* Store the rule, expand it within a window, and check every occurrence before booking any.
- *When would you use an interval tree?* When bookings may overlap, for example on one person's calendar.
- *How does a database enforce this?* In PostgreSQL, with an exclusion constraint on room and time range.

## Related

- [Optimistic locking](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/data/optimistic-locking) for booking across servers.
- [Reservation hold](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/data/reservation-hold) to hold a slot while someone decides.
