package taskscheduler

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time          { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) Advance(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

func setup(t *testing.T, workers int, onDone func(Result)) (*Scheduler, *clock) {
	t.Helper()
	c := &clock{t: time.Unix(1000, 0)}
	s, err := New(workers, c.Now, onDone)
	if err != nil {
		t.Fatal(err)
	}
	return s, c
}

var bg = context.Background()

func TestRunsInDueOrder(t *testing.T) {
	s, c := setup(t, 1, nil)
	var got []string
	add := func(name string, after time.Duration) {
		if _, err := s.At(c.Now().Add(after), func(context.Context) error { got = append(got, name); return nil }); err != nil {
			t.Fatal(err)
		}
	}
	add("late", 3*time.Second)
	add("early", time.Second)
	add("early2", time.Second)
	add("future", time.Hour)
	if n := s.RunDue(bg); n != 0 {
		t.Fatalf("%d jobs ran early", n)
	}
	c.Advance(5 * time.Second)
	if n := s.RunDue(bg); n != 3 {
		t.Fatalf("ran %d, want 3", n)
	}
	if want := []string{"early", "early2", "late"}; !reflect.DeepEqual(got, want) {
		t.Errorf("order %v, want %v", got, want)
	}
}

func TestEverySkipsMissedTicksWithoutDrift(t *testing.T) {
	var due []time.Duration
	s, c := setup(t, 1, func(r Result) { due = append(due, r.Due.Sub(time.Unix(1000, 0))) })
	if _, err := s.Every(10*time.Second, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	for _, d := range []time.Duration{10, 35, 5, 10} { // now at 10, 45, 50, 60
		c.Advance(d * time.Second)
		s.RunDue(bg)
	}
	want := []time.Duration{10 * time.Second, 20 * time.Second, 50 * time.Second, 60 * time.Second}
	if !reflect.DeepEqual(due, want) {
		t.Errorf("due %v, want %v", due, want)
	}
}

func TestCancel(t *testing.T) {
	s, c := setup(t, 1, nil)
	ran := 0
	id, _ := s.At(c.Now(), func(context.Context) error { ran++; return nil })
	if !s.Cancel(id) || s.Cancel(id) {
		t.Error("Cancel should succeed exactly once")
	}
	var self int
	self, _ = s.Every(time.Second, func(context.Context) error { ran++; s.Cancel(self); return nil })
	for range 3 {
		c.Advance(time.Second)
		s.RunDue(bg)
	}
	if ran != 1 {
		t.Errorf("ran %d times, want 1", ran)
	}
}

func TestFailuresAreReported(t *testing.T) {
	boom := errors.New("boom")
	var errs []error
	s, c := setup(t, 1, func(r Result) { errs = append(errs, r.Err) })
	_, _ = s.At(c.Now(), func(context.Context) error { return boom })
	_, _ = s.At(c.Now(), func(context.Context) error { panic("oh no") })
	s.RunDue(bg)
	if len(errs) != 2 {
		t.Fatalf("results = %v", errs)
	}
	var sawErr, sawPanic bool
	for _, e := range errs {
		sawErr = sawErr || errors.Is(e, boom)
		sawPanic = sawPanic || strings.Contains(e.Error(), "oh no")
	}
	if !sawErr || !sawPanic {
		t.Errorf("results = %v", errs)
	}
}

func TestWorkerLimit(t *testing.T) {
	s, c := setup(t, 3, nil)
	var running, peak atomic.Int32
	for range 30 {
		_, _ = s.At(c.Now(), func(context.Context) error {
			n := running.Add(1)
			for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
			}
			time.Sleep(time.Millisecond)
			running.Add(-1)
			return nil
		})
	}
	if n := s.RunDue(bg); n != 30 || peak.Load() > 3 {
		t.Errorf("ran %d, peak %d", n, peak.Load())
	}
}

// Run must notice a job that is due before the one it is sleeping for.
func TestRunWakesForEarlierJob(t *testing.T) {
	s, err := New(2, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(bg)
	defer cancel()
	stopped := make(chan struct{})
	go func() { s.Run(ctx); close(stopped) }()
	_, _ = s.At(time.Now().Add(time.Hour), func(context.Context) error { return nil })
	ran := make(chan struct{})
	_, _ = s.At(time.Now().Add(5*time.Millisecond), func(context.Context) error { close(ran); return nil })
	for _, ch := range []chan struct{}{ran, stopped} {
		select {
		case <-ch:
		case <-time.After(5 * time.Second):
			t.Fatal("timed out")
		}
		cancel()
	}
}

func TestValidation(t *testing.T) {
	s, c := setup(t, 1, nil)
	if _, err := s.At(c.Now(), nil); !errors.Is(err, ErrBadJob) {
		t.Errorf("nil func: %v", err)
	}
	if _, err := s.Every(0, func(context.Context) error { return nil }); !errors.Is(err, ErrBadJob) {
		t.Errorf("zero interval: %v", err)
	}
}
