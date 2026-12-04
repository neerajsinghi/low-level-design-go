# Task Scheduler

## Explain it like I'm 5

You have a pile of reminder notes, and the next one due is always on top. You sleep until that note's time. If someone adds an earlier note, they tap your shoulder so you don't oversleep.

*For grown-ups:* the pile is a min-heap, sleeping is a timer, and the tap is the `wake` channel.

## Requirements

- Run a job once at a time, or repeatedly at an interval.
- Limit how many jobs run at once.
- Cancel a job, including from inside itself.
- A failing or panicking job doesn't stop the others.
- Testable without sleeping.

Out of scope: persistence, cron expressions, running across several machines.

## Class diagram

```mermaid
classDiagram
    class Scheduler {
        +At(time, Func) id
        +Every(interval, Func) id
        +Cancel(id) bool
        +RunDue(ctx) int
        +Run(ctx)
    }
    class queue {
        Push(job)
        Pop() job
    }
    Scheduler *-- queue
    queue o-- job
    Scheduler ..> Result
```

## Design decisions

- **Separate the decision from the waiting.** `RunDue` holds the logic for one moment in time. `Run` only adds a timer. Nearly every test uses `RunDue` with a fake clock.
- **Take a worker slot before a job.** A job waiting for a worker is still in the heap, so it can still be cancelled.
- **Jobs never overlap themselves.** A repeating job goes back in the heap only after it finishes, and ticks missed meanwhile are skipped.
- **Ticks stay on a fixed grid.** The next time is computed from the previous due time, not from when the job ended, so it doesn't drift.

## How this implementation works

- The heap tracks each job's index, so `Cancel` removes it in O(log n).
- `wake` has a buffer of one: any number of changes collapse into a single wake-up and `poke` never blocks.
- The `onDone` hook runs before the worker slot is released, so with one worker the callbacks never overlap.
- In the example the process "sleeps" from 25s to 48s. The job due at 30s runs once at 48s, and the next run is at 50s.

**Simplification.** jobs are lost on restart. A production scheduler stores them, and uses leases so that another worker can take over after a crash.

## Trade-offs

| Choice | Gain | Cost |
| --- | --- | --- |
| Heap | O(log n) add and cancel | A timing wheel is cheaper for millions of timers |
| Skip missed ticks | No pile-up after a stall | Wrong for jobs that must run every time |
| Goroutine per run | Simple | The limit comes from a semaphore, not from a fixed pool |

## Run it

```sh
go run ./problems/task-scheduler/example
go test -race ./problems/task-scheduler
```

## Interview follow-ups

- *How do you run it on several machines?* Store jobs in a database and claim them with a lease, or elect one leader.
- *How do you add retries?* Wrap the function. The scheduler doesn't need to know.
- *How do you add priorities?* Compare priority before ID in `Less`. That only affects jobs due at the same time.

## Related

- [Leader election](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/distributed/leader-election) and [lock with fencing](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/distributed/distributed-lock-fencing) for several machines.
- [Retry with backoff](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/reliability/retry-backoff) for failing jobs.
