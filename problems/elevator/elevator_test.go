package elevator

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"testing"
)

func run(t *testing.T, b *Bank) []int {
	t.Helper()
	var floors []int
	for tick := 0; b.Pending() > 0; tick++ {
		if tick > 10_000 {
			t.Fatal("cars never finished")
		}
		for _, s := range b.Step() {
			floors = append(floors, s.Floor)
		}
	}
	return floors
}

func oneCar(t *testing.T) *Bank {
	t.Helper()
	b, err := New(10, 1, Nearest{10})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestSweepsInsteadOfServingInArrivalOrder(t *testing.T) {
	b := oneCar(t)
	for _, f := range []int{7, 2, 5} {
		must(t, b.Select(0, f))
	}
	if got, want := run(t, b), []int{2, 5, 7}; !reflect.DeepEqual(got, want) {
		t.Errorf("stops = %v, want %v", got, want)
	}
}

func TestPassesOppositeHallCallOnTheWayUp(t *testing.T) {
	b := oneCar(t)
	must(t, b.Select(0, 8))
	_, err := b.Call(4, Down)
	must(t, err)
	if got, want := run(t, b), []int{8, 4}; !reflect.DeepEqual(got, want) {
		t.Errorf("stops = %v, want %v", got, want)
	}
}

func TestTurnsRoundAtHighestDownCall(t *testing.T) {
	b := oneCar(t)
	for _, f := range []int{3, 6} {
		_, err := b.Call(f, Down)
		must(t, err)
	}
	if got, want := run(t, b), []int{6, 3}; !reflect.DeepEqual(got, want) {
		t.Errorf("stops = %v, want %v", got, want)
	}
}

func TestNearestChoosesCarOnTheWay(t *testing.T) {
	cars := []*Car{{ID: 0, Floor: 5, Dir: Down}, {ID: 1, Floor: 1, Dir: Up}}
	if got := (Nearest{10}).Choose(cars, 6, Up); got != 1 {
		t.Errorf("chose car %d, want 1", got)
	}
}

func TestValidation(t *testing.T) {
	b := oneCar(t)
	if err := b.Select(0, 10); !errors.Is(err, ErrBadFloor) {
		t.Errorf("Select(10) = %v", err)
	}
	if err := b.Select(1, 1); !errors.Is(err, ErrBadCar) {
		t.Errorf("car 1 = %v", err)
	}
	if _, err := b.Call(9, Up); err == nil {
		t.Error("up from the top floor: expected error")
	}
}

func TestLitButtonIsNotAssignedTwice(t *testing.T) {
	b, err := New(10, 2, &RoundRobin{})
	must(t, err)
	first, _ := b.Call(4, Up)
	second, _ := b.Call(4, Up)
	if first != second || b.Pending() != 1 {
		t.Errorf("cars %d and %d, pending %d", first, second, b.Pending())
	}
}

// Random traffic must always drain: no request may starve.
func TestRandomTrafficDrains(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 200 {
		b, err := New(12, 3, Nearest{12})
		must(t, err)
		for range 60 {
			f := rng.IntN(12)
			if rng.IntN(2) == 0 {
				must(t, b.Select(rng.IntN(3), f))
			} else if f < 11 && (f == 0 || rng.IntN(2) == 0) {
				_, err := b.Call(f, Up)
				must(t, err)
			} else {
				_, err := b.Call(f, Down)
				must(t, err)
			}
			b.Step()
		}
		run(t, b)
	}
}
