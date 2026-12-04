package decorator

import (
	"errors"
	"fmt"
	"testing"
)

// flaky fails its first n calls.
func flaky(n int, calls *int) Store {
	return StoreFunc(func(k string) (string, error) {
		*calls++
		if *calls <= n {
			return "", errors.New("timeout")
		}
		return "v-" + k, nil
	})
}

func TestRetryGivesUp(t *testing.T) {
	for attempts, want := range map[int]int{0: 1, 3: 3} {
		calls := 0
		if _, err := Wrap(flaky(99, &calls), Retry(attempts)).Get("a"); err == nil || calls != want {
			t.Errorf("Retry(%d): %d calls, err %v", attempts, calls, err)
		}
	}
}

func TestCacheSkipsErrors(t *testing.T) {
	calls := 0
	s := Wrap(flaky(1, &calls), Cache())
	_, first := s.Get("a")
	v, second := s.Get("a")
	_, _ = s.Get("a")
	if first == nil || second != nil || v != "v-a" || calls != 2 {
		t.Errorf("first %v, second %q %v, calls %d", first, v, second, calls)
	}
}

// Order matters: inside Retry, Log sees every attempt. Outside, only the result.
func Example() {
	log := Log(func(f string, a ...any) { fmt.Printf(f, a...) })
	for _, stack := range [][]Wrapper{{Retry(3), log}, {log, Retry(3)}} {
		calls := 0
		_, _ = Wrap(flaky(1, &calls), stack...).Get("a")
		fmt.Println("--")
	}
	// Output:
	// get a -> "" timeout
	// get a -> "v-a" <nil>
	// --
	// get a -> "v-a" <nil>
	// --
}
