// Package observer lets any number of listeners react to an event without
// the source knowing about them.
package observer

import "sync"

// Subject publishes events of type T. Its zero value is ready to use.
type Subject[T any] struct {
	mu     sync.Mutex
	nextID int
	subs   []sub[T]
}

type sub[T any] struct {
	id int
	fn func(T)
}

// Subscribe adds a listener and returns a function that removes it. Calling
// that function more than once is harmless.
func (s *Subject[T]) Subscribe(fn func(T)) (unsubscribe func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	id := s.nextID
	// Copy on write: a Publish in progress keeps iterating the old slice.
	s.subs = append(s.subs[:len(s.subs):len(s.subs)], sub[T]{id, fn})
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		var kept []sub[T]
		for _, x := range s.subs {
			if x.id != id {
				kept = append(kept, x)
			}
		}
		s.subs = kept
	}
}

// Publish calls each listener in the order it subscribed, on the caller's
// goroutine. No lock is held, so listeners may subscribe, unsubscribe or
// publish. A listener removed during a Publish may still get that event.
func (s *Subject[T]) Publish(event T) {
	s.mu.Lock()
	subs := s.subs
	s.mu.Unlock()
	for _, x := range subs {
		x.fn(event)
	}
}
