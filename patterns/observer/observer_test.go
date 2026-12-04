package observer

import (
	"fmt"
	"sync"
	"testing"
)

func TestListenerMayUnsubscribeItself(t *testing.T) {
	var s Subject[int]
	calls := 0
	var stop func()
	stop = s.Subscribe(func(int) { calls++; stop(); stop() })
	others := 0
	s.Subscribe(func(int) { others++ })
	s.Publish(1)
	s.Publish(2)
	if calls != 1 || others != 2 {
		t.Errorf("calls %d, others %d", calls, others)
	}
}

func TestConcurrentUse(t *testing.T) {
	var s Subject[int]
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			stop := s.Subscribe(func(int) {})
			s.Publish(i)
			stop()
		}()
	}
	wg.Wait()
	if len(s.subs) != 0 {
		t.Errorf("%d listeners leaked", len(s.subs))
	}
}

func Example() {
	var paid Subject[string]
	paid.Subscribe(func(id string) { fmt.Println("email receipt for", id) })
	stop := paid.Subscribe(func(id string) { fmt.Println("award points for", id) })
	paid.Publish("order-1")
	stop()
	paid.Publish("order-2")
	// Output:
	// email receipt for order-1
	// award points for order-1
	// email receipt for order-2
}
