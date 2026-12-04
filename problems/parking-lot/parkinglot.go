// Package parkinglot is a multi-level parking lot. How a spot is chosen and
// how a stay is priced are both strategies, so either can change without
// touching the lot itself.
package parkinglot

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	// ErrFull is returned when no free spot fits the vehicle.
	ErrFull = errors.New("parkinglot: no spot fits this vehicle")
	// ErrAlreadyParked is returned when the plate already has an open ticket.
	ErrAlreadyParked = errors.New("parkinglot: vehicle is already parked")
	// ErrUnknownTicket is returned for a ticket that was never issued or has
	// already been used to leave.
	ErrUnknownTicket = errors.New("parkinglot: unknown or used ticket")
)

// Size orders vehicles and spots. A vehicle fits a spot of its size or larger.
type Size int

const (
	Motorcycle Size = iota
	Car
	Truck
)

func (s Size) String() string {
	switch s {
	case Motorcycle:
		return "motorcycle"
	case Car:
		return "car"
	case Truck:
		return "truck"
	}
	return fmt.Sprintf("Size(%d)", int(s))
}

// Vehicle is what arrives at the gate.
type Vehicle struct {
	Plate string
	Size  Size
}

// Spot is one parking space.
type Spot struct {
	ID    string
	Level int
	Size  Size
}

// Ticket is issued on entry.
type Ticket struct {
	ID      string
	Vehicle Vehicle
	Spot    Spot
	Entered time.Time
}

// Receipt is issued on exit. Cents avoids floating point money.
type Receipt struct {
	Ticket Ticket
	Left   time.Time
	Cents  int64
}

// Allocator picks a spot from the free ones, which are passed in the order
// the lot was built. It returns the index of its choice, or -1 for none.
type Allocator interface {
	Pick(v Vehicle, free []Spot) int
}

// Pricer turns a stay into a price.
type Pricer interface {
	Price(size Size, stay time.Duration) int64
}

// FirstFit takes the first free spot that is big enough.
type FirstFit struct{}

// Pick implements Allocator.
func (FirstFit) Pick(v Vehicle, free []Spot) int {
	for i, s := range free {
		if s.Size >= v.Size {
			return i
		}
	}
	return -1
}

// BestFit takes the smallest spot that is big enough, so motorcycles don't
// use up truck bays. Ties go to the earliest spot.
type BestFit struct{}

// Pick implements Allocator.
func (BestFit) Pick(v Vehicle, free []Spot) int {
	best := -1
	for i, s := range free {
		if s.Size >= v.Size && (best == -1 || s.Size < free[best].Size) {
			best = i
		}
	}
	return best
}

// Hourly charges per started hour after a free grace period. A size missing
// from Rates is free.
type Hourly struct {
	Rates map[Size]int64 // cents per hour
	Grace time.Duration
}

// Price implements Pricer.
func (h Hourly) Price(size Size, stay time.Duration) int64 {
	if stay <= h.Grace {
		return 0
	}
	hours := int64((stay + time.Hour - 1) / time.Hour)
	return hours * h.Rates[size]
}

// Lot is safe for concurrent use by many gates.
type Lot struct {
	alloc Allocator
	price Pricer
	now   func() time.Time

	mu      sync.Mutex
	spots   []Spot
	taken   map[string]bool   // spot ID
	tickets map[string]Ticket // open tickets by ticket ID
	parked  map[string]bool   // plate
	nextID  int
}

// New builds a lot. A nil now means time.Now.
func New(spots []Spot, alloc Allocator, price Pricer, now func() time.Time) (*Lot, error) {
	if len(spots) == 0 || alloc == nil || price == nil {
		return nil, errors.New("parkinglot: spots, allocator and pricer are required")
	}
	seen := make(map[string]bool, len(spots))
	for _, s := range spots {
		if s.ID == "" || seen[s.ID] {
			return nil, fmt.Errorf("parkinglot: empty or duplicate spot ID %q", s.ID)
		}
		seen[s.ID] = true
	}
	if now == nil {
		now = time.Now
	}
	return &Lot{
		alloc: alloc, price: price, now: now,
		spots:   append([]Spot(nil), spots...),
		taken:   make(map[string]bool),
		tickets: make(map[string]Ticket),
		parked:  make(map[string]bool),
	}, nil
}

// Enter assigns a spot and issues a ticket. Choosing and taking the spot
// happen under one lock, so two gates can never hand out the same spot.
func (l *Lot) Enter(v Vehicle) (Ticket, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.parked[v.Plate] {
		return Ticket{}, ErrAlreadyParked
	}
	free := l.free()
	i := l.alloc.Pick(v, free)
	if i < 0 {
		return Ticket{}, ErrFull
	}
	l.nextID++
	t := Ticket{ID: fmt.Sprintf("T%d", l.nextID), Vehicle: v, Spot: free[i], Entered: l.now()}
	l.taken[t.Spot.ID] = true
	l.tickets[t.ID] = t
	l.parked[v.Plate] = true
	return t, nil
}

// Exit closes the ticket, frees the spot and prices the stay.
func (l *Lot) Exit(ticketID string) (Receipt, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t, ok := l.tickets[ticketID]
	if !ok {
		return Receipt{}, ErrUnknownTicket
	}
	delete(l.tickets, ticketID)
	delete(l.taken, t.Spot.ID)
	delete(l.parked, t.Vehicle.Plate)
	left := l.now()
	return Receipt{Ticket: t, Left: left, Cents: l.price.Price(t.Vehicle.Size, left.Sub(t.Entered))}, nil
}

// Free counts free spots by size, for the sign at the entrance.
func (l *Lot) Free() map[Size]int {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make(map[Size]int)
	for _, s := range l.free() {
		out[s.Size]++
	}
	return out
}

func (l *Lot) free() []Spot {
	var out []Spot
	for _, s := range l.spots {
		if !l.taken[s.ID] {
			out = append(out, s)
		}
	}
	return out
}
