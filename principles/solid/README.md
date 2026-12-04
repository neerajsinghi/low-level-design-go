# SOLID in Go

One small domain, invoices, with each principle applied in [solid.go](solid.go). The "before" snippets below are the designs it replaces.

## Explain it like I'm 5

Keep your toys in separate labelled boxes. Add a new box instead of cutting up an old one. If a box says "cars", it had better have cars in it. Only take the box you need, and ask for "something to draw with" instead of one special pen.

*For grown-ups:* that is single responsibility, open/closed, Liskov substitution, interface segregation and dependency inversion, in order.

## Single responsibility

A type should have one reason to change.

```go
// Before: a tax change, a layout change and a schema change all edit Invoice.
func (i Invoice) Total() int64
func (i Invoice) Print()
func (i Invoice) SaveToDB(db *sql.DB) error
```

After: `Invoice` does arithmetic, `Text` does layout, and `Memory` does storage.

## Open/closed

Add behaviour by adding code, not by editing code that works.

```go
// Before: every new discount edits this switch.
switch kind {
case "percent": total -= total * n / 100
case "flat":    total -= n
}
```

After: each discount is an `Adjustment`, and `Total` applies a list of them. Order is explicit, and the tests show that it changes the result.

Don't do this in advance. A switch with two cases that never change is fine.

## Liskov substitution

An implementation must keep the promises of the interface, not just its method signatures. The compiler can't check that `Read` returns `ErrNotFound` for a missing invoice.

After: the contract is written on `Reader`, and `CheckReader` tests any implementation against it. The test suite includes `silent`, which compiles and breaks the contract, to prove that the check catches it. The standard library's `testing/fstest.TestFS` does the same job for file systems.

## Interface segregation

Callers shouldn't depend on methods they don't use.

```go
// Before: a read-only report must be given something that can delete invoices.
type Store interface { Read; Write; Delete; Migrate }
```

After: `Reader` and `Writer` are separate. Go interfaces are satisfied implicitly, so the consumer can declare exactly the one it needs.

## Dependency inversion

High-level policy shouldn't construct low-level details.

```go
// Before: billing can't be tested without a database.
func Due(id string) int64 { db := postgres.Connect(os.Getenv("DB")); ... }
```

After: `Biller` is given a `Reader`. Tests pass a map.

## Run it

```sh
go test -v ./principles/solid
```
