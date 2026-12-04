// Package meetingscheduler books meeting rooms. Each room keeps its bookings
// sorted and non-overlapping, so a conflict check is one binary search.
package meetingscheduler

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"sync"
	"time"
)

var (
	// ErrNoRoom is returned when no suitable room is free.
	ErrNoRoom = errors.New("meetingscheduler: no suitable room is free")
	// ErrBadRequest is returned for an empty slot or no attendees.
	ErrBadRequest = errors.New("meetingscheduler: invalid request")
	// ErrNotFound is returned when cancelling an unknown booking.
	ErrNotFound = errors.New("meetingscheduler: booking not found")
)

// Slot is half-open: [Start, End). Back-to-back meetings don't overlap.
type Slot struct{ Start, End time.Time }

// Room is a bookable room.
type Room struct {
	Name  string
	Seats int
}

// Booking is a confirmed meeting.
type Booking struct {
	ID    int
	Room  string
	Title string
	Slot  Slot
}

type calendar struct {
	room     Room
	bookings []Booking // sorted by start, never overlapping
}

// find returns where a slot would be inserted and whether it is free there.
// Because bookings don't overlap, they are sorted by end as well as start,
// and only the first one ending after s.Start can conflict.
func (c *calendar) find(s Slot) (int, bool) {
	i := sort.Search(len(c.bookings), func(i int) bool { return c.bookings[i].Slot.End.After(s.Start) })
	return i, i == len(c.bookings) || !c.bookings[i].Slot.Start.Before(s.End)
}

// Scheduler is safe for concurrent use.
type Scheduler struct {
	mu     sync.Mutex
	rooms  []*calendar // smallest first
	nextID int
}

// New returns a scheduler for the given rooms.
func New(rooms ...Room) (*Scheduler, error) {
	s := &Scheduler{}
	seen := map[string]bool{}
	for _, r := range rooms {
		if r.Name == "" || r.Seats < 1 || seen[r.Name] {
			return nil, fmt.Errorf("meetingscheduler: invalid or duplicate room %+v", r)
		}
		seen[r.Name] = true
		s.rooms = append(s.rooms, &calendar{room: r})
	}
	sort.SliceStable(s.rooms, func(i, j int) bool { return s.rooms[i].room.Seats < s.rooms[j].room.Seats })
	return s, nil
}

// Book reserves the smallest free room that seats everyone.
func (s *Scheduler) Book(title string, people int, slot Slot) (Booking, error) {
	if people < 1 || !slot.Start.Before(slot.End) {
		return Booking{}, ErrBadRequest
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.rooms {
		if c.room.Seats < people {
			continue
		}
		if i, free := c.find(slot); free {
			s.nextID++
			b := Booking{s.nextID, c.room.Name, title, slot}
			c.bookings = slices.Insert(c.bookings, i, b)
			return b, nil
		}
	}
	return Booking{}, ErrNoRoom
}

// Cancel frees a booking.
func (s *Scheduler) Cancel(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.rooms {
		if i := slices.IndexFunc(c.bookings, func(b Booking) bool { return b.ID == id }); i >= 0 {
			c.bookings = slices.Delete(c.bookings, i, i+1)
			return nil
		}
	}
	return ErrNotFound
}

// NextFree finds the earliest slot of length d within the window for which
// some room seats everyone. It does not reserve it.
func (s *Scheduler) NextFree(people int, d time.Duration, window Slot) (Slot, error) {
	if people < 1 || d <= 0 {
		return Slot{}, ErrBadRequest
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var best Slot
	found := false
	for _, c := range s.rooms {
		if c.room.Seats < people {
			continue
		}
		at := Slot{window.Start, window.Start.Add(d)}
		for !at.End.After(window.End) {
			i, free := c.find(at)
			if free {
				if !found || at.Start.Before(best.Start) {
					best, found = at, true
				}
				break
			}
			at.Start = c.bookings[i].Slot.End // jump past the conflict
			at.End = at.Start.Add(d)
		}
	}
	if !found {
		return Slot{}, ErrNoRoom
	}
	return best, nil
}

// Agenda returns a room's bookings in time order.
func (s *Scheduler) Agenda(room string) []Booking {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.rooms {
		if c.room.Name == room {
			return slices.Clone(c.bookings)
		}
	}
	return nil
}
