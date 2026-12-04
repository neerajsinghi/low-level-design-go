# Adapter

## Explain it like I'm 5

Your charger doesn't fit the wall socket in another country. You don't rebuild the wall. You put a small plug in between.

*For grown-ups:* the wall is a vendor SDK, your charger is the interface your code uses, and the plug is the adapter.

## Problem

A vendor client has its own units, argument order and error codes. If it is called directly, those details spread through the code, and switching vendors means a rewrite.

## Solution

Define the small interface the application wants. One adapter type implements it by translating to the vendor: cents to a decimal string, code 51 to `ErrDeclined`. Only the adapter imports the SDK.

## Diagram

```mermaid
flowchart LR
    A["Checkout"] --> I["Charger interface"]
    I --> L["Legacy adapter"] --> V["Vendor SDK"]
    I --> F["ChargerFunc for tests"]
```

## When to use it

- At the edge with any third-party or legacy code.
- To replace a dependency in tests.

## When not to use it

- Around your own code that you could simply change.
- When the adapter starts holding business rules.

## In the Go standard library

`http.HandlerFunc` adapts a function to `http.Handler`, and `bufio.NewReader` adapts an unbuffered reader. `ChargerFunc` copies the first idea.

## Run it

```sh
go test -v ./patterns/adapter
```

## Related

- [Decorator](../decorator) keeps the interface and adds behaviour. An adapter changes the interface.
- [Strangler fig](https://github.com/neerajsinghi/system-design-patterns-go/tree/main/patterns/architecture/strangler-fig) applies the idea to whole systems.
