// Package taskscheduler runs jobs at a time, once or repeatedly. Pending jobs
// sit in a min-heap ordered by due time, so the next one is always on top.
// RunDue does the work for a given moment and Run drives it from a timer, so
// tests can use RunDue with a fake clock and never sleep.
package taskscheduler

import (
	"container/heap"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ErrBadJob is returned for a nil function or a non-positive interval.
var ErrBadJob = errors.New("taskscheduler: need a function and a positive interval")

// Func is the work. A panic is recovered and reported as an error.
type Func func(ctx context.Context) error

// Result is passed to the OnDone hook after each run.
type Result struct {
	ID  int
	Due time.Time
	Err error
}

type job struct {
	id       int
	due      time.Time
	interval time.Duration // 0 for one-off jobs
	fn       Func
	index    int // position in the heap, -1 while running
	canceled bool
}

type queue []*job

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	if q[i].due.Equal(q[j].due) {
		return q[i].id < q[j].id // equal times run in the order they were added
	}
	return q[i].due.Before(q[j].due)
}
func (q queue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].index, q[j].index = i, j
}
func (q *queue) Push(x any) {
	j := x.(*job)
	j.index = len(*q)
	*q = append(*q, j)
}
func (q *queue) Pop() any {
	old := *q
	j := old[len(old)-1]
	old[len(old)-1] = nil
	*q = old[:len(old)-1]
	j.index = -1
	return j
}

// Scheduler is safe for concurrent use. Jobs may add and cancel jobs.
type Scheduler struct {
	now    func() time.Time
	onDone func(Result)
	sem    chan struct{} // limits jobs running at once
	wake   chan struct{} // tells Run that the earliest job changed

	mu     sync.Mutex
	q      queue
	jobs   map[int]*job
	nextID int
}

// New returns a scheduler running at most workers jobs at once. now and
// onDone may be nil. onDone runs on the job's worker, so up to workers calls
// can overlap, and a slow hook delays the next job.
func New(workers int, now func() time.Time, onDone func(Result)) (*Scheduler, error) {
	if workers < 1 {
		return nil, errors.New("taskscheduler: need at least one worker")
	}
	if now == nil {
		now = time.Now
	}
	if onDone == nil {
		onDone = func(Result) {}
	}
	return &Scheduler{
		now: now, onDone: onDone,
		sem: make(chan struct{}, workers), wake: make(chan struct{}, 1),
		jobs: map[int]*job{},
	}, nil
}

// At runs fn once at t, or as soon as possible if t has passed.
func (s *Scheduler) At(t time.Time, fn Func) (int, error) {
	if fn == nil {
		return 0, ErrBadJob
	}
	return s.add(&job{due: t, fn: fn}), nil
}

// Every runs fn each interval, starting one interval from now. A job never
// overlaps itself, and runs missed while it was busy are skipped, not queued.
func (s *Scheduler) Every(interval time.Duration, fn Func) (int, error) {
	if fn == nil || interval <= 0 {
		return 0, ErrBadJob
	}
	return s.add(&job{due: s.now().Add(interval), interval: interval, fn: fn}), nil
}

func (s *Scheduler) add(j *job) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	j.id = s.nextID
	s.jobs[j.id] = j
	heap.Push(&s.q, j)
	s.poke()
	return j.id
}

// Cancel stops future runs and reports whether the job existed. A run that
// has already started is not interrupted.
func (s *Scheduler) Cancel(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[id]
	if !ok {
		return false
	}
	delete(s.jobs, id)
	j.canceled = true
	if j.index >= 0 {
		heap.Remove(&s.q, j.index)
	}
	return true
}

// RunDue starts every job due now, waits for them and returns how many ran.
func (s *Scheduler) RunDue(ctx context.Context) int {
	var wg sync.WaitGroup
	n := s.startDue(ctx, &wg)
	wg.Wait()
	return n
}

// Run executes jobs as they come due until ctx is cancelled, then waits for
// running jobs to return.
func (s *Scheduler) Run(ctx context.Context) {
	var wg sync.WaitGroup
	defer wg.Wait()
	for ctx.Err() == nil {
		s.startDue(ctx, &wg)
		var timer <-chan time.Time
		s.mu.Lock()
		if len(s.q) > 0 {
			timer = time.After(s.q[0].due.Sub(s.now()))
		}
		s.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-timer: // nil when there is nothing to wait for
		case <-s.wake:
		}
	}
}

func (s *Scheduler) startDue(ctx context.Context, wg *sync.WaitGroup) int {
	now := s.now()
	n := 0
	for {
		// Take a worker slot before a job, so waiting jobs stay cancellable.
		select {
		case s.sem <- struct{}{}:
		case <-ctx.Done():
			return n
		}
		s.mu.Lock()
		if len(s.q) == 0 || s.q[0].due.After(now) {
			s.mu.Unlock()
			<-s.sem
			return n
		}
		j := heap.Pop(&s.q).(*job)
		s.mu.Unlock()
		n++
		wg.Add(1)
		go func() {
			defer wg.Done()
			due := j.due
			err := call(ctx, j.fn)
			s.finish(j)
			s.onDone(Result{j.id, due, err}) // still holding the slot, so one worker means one callback at a time
			<-s.sem
		}()
	}
}

// finish forgets a one-off job, or puts a repeating one back at its next
// future tick. Ticks stay on the original grid, so they don't drift.
func (s *Scheduler) finish(j *job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if j.canceled {
		return
	}
	if j.interval == 0 {
		delete(s.jobs, j.id)
		return
	}
	missed := max(0, s.now().Sub(j.due)/j.interval)
	j.due = j.due.Add((missed + 1) * j.interval)
	heap.Push(&s.q, j)
	s.poke()
}

func (s *Scheduler) poke() {
	select {
	case s.wake <- struct{}{}:
	default: // a wake-up is already pending
	}
}

func call(ctx context.Context, fn Func) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("taskscheduler: job panicked: %v", r)
		}
	}()
	return fn(ctx)
}
