// Package solid shows each SOLID principle on one small domain, invoices.
// Every section names the design it replaces; README.md has the "before".
package solid

import (
	"errors"
	"fmt"
	"strings"
)

// Invoice knows its own arithmetic and nothing about output or storage.
// (Single responsibility.)
type Invoice struct {
	ID    string
	Lines []Line
}

// Line is one row of an invoice.
type Line struct {
	Item  string
	Qty   int64
	Cents int64 // per unit
}

// Subtotal is the sum before any adjustments.
func (i Invoice) Subtotal() int64 {
	var t int64
	for _, l := range i.Lines {
		t += l.Qty * l.Cents
	}
	return t
}

// Text renders an invoice. A change of layout touches only this function.
func Text(i Invoice) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Invoice %s\n", i.ID)
	for _, l := range i.Lines {
		fmt.Fprintf(&b, "%d x %s @ %d\n", l.Qty, l.Item, l.Cents)
	}
	return b.String()
}

// Adjustment changes a running total. New discounts and taxes are new types,
// so Total never needs editing. (Open/closed.)
type Adjustment interface {
	Apply(cents int64) int64
}

// PercentOff takes a percentage off, rounding the discount down.
type PercentOff int64

// Apply implements Adjustment.
func (p PercentOff) Apply(c int64) int64 { return c - c*int64(p)/100 }

// FlatOff takes an amount off, but never goes below zero.
type FlatOff int64

// Apply implements Adjustment.
func (f FlatOff) Apply(c int64) int64 { return max(0, c-int64(f)) }

// Total applies adjustments in order.
func Total(i Invoice, adj ...Adjustment) int64 {
	t := i.Subtotal()
	for _, a := range adj {
		t = a.Apply(t)
	}
	return t
}

// ErrNotFound is part of the Reader contract.
var ErrNotFound = errors.New("solid: invoice not found")

// Reader and Writer are separate so a reporting job can ask for reads only.
// (Interface segregation.)
//
// Contract: Read returns ErrNotFound for an unknown ID, never a zero Invoice
// with a nil error. Every implementation must keep to it, and CheckReader
// lets each one prove that it does. (Liskov substitution.)
type Reader interface {
	Read(id string) (Invoice, error)
}

// Writer stores invoices.
type Writer interface {
	Write(Invoice) error
}

// Memory is a Reader and a Writer.
type Memory map[string]Invoice

// Read implements Reader.
func (m Memory) Read(id string) (Invoice, error) {
	i, ok := m[id]
	if !ok {
		return Invoice{}, ErrNotFound
	}
	return i, nil
}

// Write implements Writer.
func (m Memory) Write(i Invoice) error { m[i.ID] = i; return nil }

// CheckReader reports how r breaks the Reader contract, given an ID that is
// stored and one that is not.
func CheckReader(r Reader, stored, missing string) error {
	if i, err := r.Read(stored); err != nil || i.ID != stored {
		return fmt.Errorf("Read(%q) = %+v, %v", stored, i, err)
	}
	if _, err := r.Read(missing); !errors.Is(err, ErrNotFound) {
		return fmt.Errorf("Read(%q) error = %v, want ErrNotFound", missing, err)
	}
	return nil
}

// Biller depends on the small interface it needs, which it is given rather
// than constructing a database client itself. (Dependency inversion.)
type Biller struct{ Invoices Reader }

// Due is the amount to charge for an invoice.
func (b Biller) Due(id string, adj ...Adjustment) (int64, error) {
	i, err := b.Invoices.Read(id)
	if err != nil {
		return 0, fmt.Errorf("billing %s: %w", id, err)
	}
	return Total(i, adj...), nil
}
