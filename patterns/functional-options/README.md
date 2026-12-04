# Functional Options

## Explain it like I'm 5

You order a burger and it comes the normal way. If you want extra cheese or no onions, you say so. You don't have to list every ingredient each time.

*For grown-ups:* the normal way is the defaults, and each request is an option function.

## Problem

A constructor with many optional settings turns into `New(addr, 5*time.Second, 2, nil, false)`. Nobody can read the call, and adding a setting breaks every caller.

## Solution

Each option is a function that changes one setting. `New` starts from the defaults, applies the options in order, and returns every validation error joined together.

## Diagram

```mermaid
flowchart LR
    D["Defaults"] --> T["WithTimeout"] --> R["WithRetries"] --> V{"Any errors?"}
    V -->|no| C["Client"]
    V -->|yes| E["All errors joined"]
```

## When to use it

- A public constructor whose settings will grow.
- Settings that need validation.

## When not to use it

- One or two required values: use plain parameters.
- Settings loaded from a file: a `Config` struct maps to it directly.

## In the Go standard library

`slog.HandlerOptions` and `http.Server` use the alternative, a struct whose zero values mean defaults. Compare the two styles before choosing.

## Run it

```sh
go test -v ./patterns/functional-options
```

## Related

- [Factory registry](../factory-registry) chooses the type. Options configure it.
