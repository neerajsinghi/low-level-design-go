// Package elevator simulates a bank of elevators. Each car sweeps in one
// direction until nothing is left ahead of it (the LOOK algorithm), and a
// dispatcher strategy assigns hall calls to cars. Time moves only when Step
// is called, so the simulation is deterministic.
package elevator

import (
	"errors"
	"fmt"
)

// ErrBadFloor is returned for a floor outside the building.
var ErrBadFloor = errors.New("elevator: floor out of range")

// ErrBadCar is returned for a car index that does not exist.
var ErrBadCar = errors.New("elevator: no such car")

// Direction a car is committed to.
type Direction int

const (
	Down Direction = iota - 1
	Idle
	Up
)

func (d Direction) String() string {
	return [...]string{"down", "idle", "up"}[d+1]
}

// Car is one elevator. Hall calls are kept per direction so that a car going
// up does not stop for someone who wants to go down, unless it is turning
// round there anyway.
type Car struct {
	ID    int
	Floor int
	Dir   Direction

	cabin map[int]bool // floors requested from inside
	up    map[int]bool // hall calls wanting to go up
	down  map[int]bool // hall calls wanting to go down
}

// Pending is the number of stops the car still has to serve.
func (c *Car) Pending() int { return len(c.cabin) + len(c.up) + len(c.down) }

func (c *Car) ahead(d Direction) bool {
	for _, set := range []map[int]bool{c.cabin, c.up, c.down} {
		for f := range set {
			if (f-c.Floor)*int(d) > 0 {
				return true
			}
		}
	}
	return false
}

// open serves the current floor and reports whether the doors opened.
func (c *Car) open() bool {
	f := c.Floor
	stop := c.cabin[f]
	delete(c.cabin, f)

	// Commit to a direction before serving hall calls: keep going if there is
	// work ahead, otherwise serve the call here, otherwise turn round.
	switch {
	case c.Dir != Idle && c.ahead(c.Dir):
	case c.Dir == Up && c.up[f], c.Dir == Down && c.down[f]:
	case c.up[f]:
		c.Dir = Up
	case c.down[f]:
		c.Dir = Down
	case c.ahead(Up):
		c.Dir = Up
	case c.ahead(Down):
		c.Dir = Down
	default:
		c.Dir = Idle
	}
	if c.Dir == Up && c.up[f] {
		delete(c.up, f)
		stop = true
	}
	if c.Dir == Down && c.down[f] {
		delete(c.down, f)
		stop = true
	}
	return stop
}

// step opens the doors or moves one floor. It reports whether doors opened.
func (c *Car) step() bool {
	if c.open() {
		return true
	}
	if c.Dir != Idle && c.ahead(c.Dir) {
		c.Floor += int(c.Dir)
	}
	return false
}

// Dispatcher chooses which car answers a hall call. It must return an index
// into cars, which is never empty.
type Dispatcher interface {
	Choose(cars []*Car, floor int, d Direction) int
}

// Nearest prefers cars that are idle or already heading towards the caller
// in the caller's direction, then the shortest distance, then the lowest ID.
type Nearest struct{ Floors int }

// Choose implements Dispatcher.
func (n Nearest) Choose(cars []*Car, floor int, d Direction) int {
	best, bestCost := 0, int(^uint(0)>>1)
	for i, c := range cars {
		cost := abs(c.Floor - floor)
		onTheWay := c.Dir == d && (floor-c.Floor)*int(d) >= 0
		if c.Dir != Idle && !onTheWay {
			cost += 2 * n.Floors // worse than any car that can come directly
		}
		if cost < bestCost {
			best, bestCost = i, cost
		}
	}
	return best
}

// RoundRobin ignores where the cars are. It exists to compare against.
type RoundRobin struct{ next int }

// Choose implements Dispatcher.
func (r *RoundRobin) Choose(cars []*Car, _ int, _ Direction) int {
	i := r.next % len(cars)
	r.next++
	return i
}

// Stop records doors opening.
type Stop struct{ Car, Floor int }

// Bank is a group of cars behind one set of hall buttons. It is driven by a
// single control loop and is not safe for concurrent use.
type Bank struct {
	floors   int
	cars     []*Car
	dispatch Dispatcher
}

// New builds a bank serving floors 0 to floors-1, with every car at floor 0.
func New(floors, cars int, d Dispatcher) (*Bank, error) {
	if floors < 2 || cars < 1 || d == nil {
		return nil, errors.New("elevator: need 2+ floors, 1+ cars and a dispatcher")
	}
	b := &Bank{floors: floors, dispatch: d}
	for i := range cars {
		b.cars = append(b.cars, &Car{ID: i, cabin: map[int]bool{}, up: map[int]bool{}, down: map[int]bool{}})
	}
	return b, nil
}

// Call is a hall button press. It returns the index of the assigned car.
func (b *Bank) Call(floor int, d Direction) (int, error) {
	if floor < 0 || floor >= b.floors {
		return 0, ErrBadFloor
	}
	if d == Idle || (d == Up && floor == b.floors-1) || (d == Down && floor == 0) {
		return 0, fmt.Errorf("elevator: cannot go %v from floor %d", d, floor)
	}
	for i, c := range b.cars { // pressing a lit button changes nothing
		if (d == Up && c.up[floor]) || (d == Down && c.down[floor]) {
			return i, nil
		}
	}
	i := b.dispatch.Choose(b.cars, floor, d)
	if d == Up {
		b.cars[i].up[floor] = true
	} else {
		b.cars[i].down[floor] = true
	}
	return i, nil
}

// Select is a button press inside a car.
func (b *Bank) Select(car, floor int) error {
	if car < 0 || car >= len(b.cars) {
		return ErrBadCar
	}
	if floor < 0 || floor >= b.floors {
		return ErrBadFloor
	}
	b.cars[car].cabin[floor] = true
	return nil
}

// Step advances every car by one tick and returns the doors that opened.
func (b *Bank) Step() []Stop {
	var stops []Stop
	for i, c := range b.cars {
		if c.step() {
			stops = append(stops, Stop{i, c.Floor})
		}
	}
	return stops
}

// Pending is the number of stops left across all cars.
func (b *Bank) Pending() int {
	n := 0
	for _, c := range b.cars {
		n += c.Pending()
	}
	return n
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
