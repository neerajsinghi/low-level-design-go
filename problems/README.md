# Low level design problems

Classic object-design interview questions, each with requirements, a diagram, the decisions behind the design, tests and a runnable example.

| Problem | What it teaches | The trap |
| --- | --- | --- |
| [Parking lot](parking-lot) | Strategy, atomic claim | A class per vehicle type that has no behaviour |
| [Elevator](elevator) | Separating dispatch from scheduling | Serving requests in arrival order |
| [Vending machine](vending-machine) | State, change-making | Greedy change with limited coins |
| [Expense sharing](expense-sharing) | Invariants, integer money | Floats, and lost cents |
| [Tic-tac-toe](tic-tac-toe) | Rules apart from players, O(1) win check | Rescanning the board on each move |
| [Meeting scheduler](meeting-scheduler) | Intervals, half-open ranges | Checking then booking without a lock |
| [In-memory file system](in-memory-filesystem) | Composite, precise errors | Moving a directory into itself |
| [Task scheduler](task-scheduler) | Heaps, concurrency, testable time | Sleeping past a newly added earlier job |

LRU and LFU caches, iterators and rate limiters are covered in [dsa-interview-go](https://github.com/neerajsinghi/dsa-interview-go/tree/main/course/20-design-problems).
