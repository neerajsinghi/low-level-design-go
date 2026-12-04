# Observer

## Explain it like I'm 5

When the ice cream van rings its bell, everyone who wants ice cream comes out. The driver doesn't need a list of the children. If you've had enough, you stop listening.

*For grown-ups:* the van is the `Subject`, the bell is `Publish`, and the children are subscribers.

## Problem

The order code calls email, then points, then analytics. Every new reaction means editing the order code, which now depends on all of them.

## Solution

The source publishes an event, and listeners subscribe. `Subscribe` returns a function that removes the listener, so there is nothing to look up later.

## Diagram

```mermaid
sequenceDiagram
    participant O as Orders
    participant S as Subject
    participant E as Email
    participant P as Points
    E->>S: Subscribe
    P->>S: Subscribe
    O->>S: Publish order paid
    S->>E: order paid
    S->>P: order paid
```

## When to use it

- Several independent reactions to one event in a process.
- The source shouldn't know who listens.

## When not to use it

- The caller needs a result or an error back: call the function directly.
- Events must survive a crash: use a queue or an outbox.

## In the Go standard library

`signal.Notify` delivers over a channel, and `context.AfterFunc` returns a stop function as `Subscribe` does.

The subscriber list is copied on write and no lock is held during callbacks, so a listener can unsubscribe itself without a deadlock.

## Run it

```sh
go test -v ./patterns/observer
```

## Related

- [Pub/Sub](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/distributed/pub-sub) is the version between processes.
- [Transactional outbox](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/distributed/transactional-outbox) is for events that must not be lost.
