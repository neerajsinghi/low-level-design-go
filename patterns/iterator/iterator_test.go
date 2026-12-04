package iterator

import (
	"errors"
	"fmt"
	"testing"
)

func pages(fetches *int) func(string) (Page[int], error) {
	return func(cursor string) (Page[int], error) {
		*fetches++
		switch cursor {
		case "":
			return Page[int]{[]int{1, 2}, "p2"}, nil
		case "p2":
			return Page[int]{nil, "p3"}, nil // an empty page is not the end
		case "p3":
			return Page[int]{[]int{3}, ""}, nil
		}
		return Page[int]{}, fmt.Errorf("bad cursor %q", cursor)
	}
}

func TestBreakStopsFetching(t *testing.T) {
	n := 0
	for v := range All(pages(&n)) {
		if v == 2 {
			break
		}
	}
	if n != 1 {
		t.Errorf("fetched %d pages, want 1", n)
	}
}

func TestErrorEndsIteration(t *testing.T) {
	boom := errors.New("boom")
	count := 0
	for _, err := range All(func(string) (Page[int], error) { return Page[int]{}, boom }) {
		count++
		if !errors.Is(err, boom) {
			t.Errorf("err = %v", err)
		}
	}
	if count != 1 {
		t.Errorf("yielded %d times", count)
	}
}

func Example() {
	n := 0
	for v, err := range All(pages(&n)) {
		fmt.Println(v, err)
	}
	fmt.Println("pages fetched:", n)
	// Output:
	// 1 <nil>
	// 2 <nil>
	// 3 <nil>
	// pages fetched: 3
}
