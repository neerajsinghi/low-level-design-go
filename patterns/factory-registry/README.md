# Factory Registry

## Explain it like I'm 5

In a toy shop you say "robot" and the shopkeeper makes a robot. You don't need to know how. If you ask for something they don't make, they tell you what they do have.

*For grown-ups:* the shopkeeper is the registry and each toy name maps to a constructor.

## Problem

Choosing an implementation from configuration leads to a switch that imports every implementation and grows with each new one.

## Solution

Implementations register a constructor under a name. `New("email:ops@example.com")` looks up the name and passes on the argument. Duplicate names are an error, and an unknown name lists the valid ones.

## Diagram

```mermaid
flowchart LR
    S["Spec name and arg"] --> R["Registry"]
    R -->|email| E["email notifier"]
    R -->|sms| M["sms notifier"]
    R -->|unknown| X["Error listing known names"]
```

## When to use it

- Plugins or drivers chosen at run time.
- Code that must not import every implementation.

## When not to use it

- Two or three fixed choices: a switch is easier to follow and the compiler sees it all.

## In the Go standard library

`database/sql.Register` and `image.RegisterFormat` work this way, with a global registry filled in by `init`. This version is a value, so tests don't share state.

## Run it

```sh
go test -v ./patterns/factory-registry
```

## Related

- [Functional options](../functional-options)
- [Adapter](../adapter) makes a third-party type fit the registered interface.
