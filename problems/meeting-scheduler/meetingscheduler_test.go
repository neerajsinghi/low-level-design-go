package meetingscheduler

import (
	"errors"
	"math/rand/v2"
	"sync"
	"testing"
	"time"
)

var day = time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)

func slot(from, to int) Slot {
	return Slot{day.Add(time.Duration(from) * time.Minute), day.Add(time.Duration(to) * time.Minute)}
}

func newSched(t *testing.T, rooms ...Room) *Scheduler {
	t.Helper()
	s, err := New(rooms...)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestConflicts(t *testing.T) {
	tests := []struct {
		name string
		s    Slot
		ok   bool
	}{
		{"ends as it starts", slot(0, 60), true},
		{"starts as it ends", slot(120, 180), true},
		{"same", slot(60, 120), false},
		{"inside", slot(70, 80), false},
		{"around", slot(0, 200), false},
		{"overlaps start", slot(30, 61), false},
		{"overlaps end", slot(119, 130), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSched(t, Room{"a", 4})
			if _, err := s.Book("existing", 2, slot(60, 120)); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Book("new", 2, tt.s); (err == nil) != tt.ok {
				t.Errorf("err = %v, want ok %v", err, tt.ok)
			}
		})
	}
}

func TestSmallestRoomThatFits(t *testing.T) {
	s := newSched(t, Room{"hall", 50}, Room{"booth", 2})
	for _, want := range []string{"booth", "hall"} {
		if b, err := s.Book("1:1", 2, slot(0, 30)); err != nil || b.Room != want {
			t.Errorf("got %q, %v; want %q", b.Room, err, want)
		}
	}
	if _, err := s.Book("1:1", 2, slot(0, 30)); !errors.Is(err, ErrNoRoom) {
		t.Errorf("err = %v", err)
	}
	if _, err := s.Book("backwards", 2, slot(30, 0)); !errors.Is(err, ErrBadRequest) {
		t.Errorf("err = %v", err)
	}
}

func TestCancel(t *testing.T) {
	s := newSched(t, Room{"a", 4})
	b, _ := s.Book("x", 1, slot(0, 60))
	if err := s.Cancel(b.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Cancel(b.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second cancel: %v", err)
	}
	if _, err := s.Book("y", 1, slot(0, 60)); err != nil {
		t.Errorf("slot not freed: %v", err)
	}
}

func TestNextFree(t *testing.T) {
	s := newSched(t, Room{"a", 4})
	_, _ = s.Book("x", 1, slot(0, 60))
	_, _ = s.Book("y", 1, slot(75, 120))
	if got, err := s.NextFree(1, 15*time.Minute, slot(0, 480)); err != nil || got != slot(60, 75) {
		t.Errorf("15m: %v, %v", got, err)
	}
	if got, err := s.NextFree(1, 30*time.Minute, slot(0, 480)); err != nil || got != slot(120, 150) {
		t.Errorf("30m: %v, %v", got, err)
	}
	if _, err := s.NextFree(1, 30*time.Minute, slot(0, 140)); !errors.Is(err, ErrNoRoom) {
		t.Errorf("window too short: %v", err)
	}
	if _, err := s.NextFree(9, time.Minute, slot(0, 480)); !errors.Is(err, ErrNoRoom) {
		t.Errorf("too many people: %v", err)
	}
}

func TestConcurrentBookingsNeverOverlap(t *testing.T) {
	s := newSched(t, Room{"a", 4}, Room{"b", 4})
	var wg sync.WaitGroup
	for w := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewPCG(uint64(w), 9))
			for range 200 {
				from := rng.IntN(1000)
				if b, err := s.Book("m", 1, slot(from, from+1+rng.IntN(60))); err == nil && rng.IntN(3) == 0 {
					if err := s.Cancel(b.ID); err != nil {
						t.Error(err)
					}
				}
			}
		}()
	}
	wg.Wait()
	for _, r := range []string{"a", "b"} {
		agenda := s.Agenda(r)
		if len(agenda) == 0 {
			t.Errorf("room %s: nothing booked", r)
		}
		for i := 1; i < len(agenda); i++ {
			if agenda[i].Slot.Start.Before(agenda[i-1].Slot.End) {
				t.Errorf("room %s: %v overlaps %v", r, agenda[i-1], agenda[i])
			}
		}
	}
}
