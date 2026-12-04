package parkinglot

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

var rates = Hourly{Rates: map[Size]int64{Motorcycle: 100, Car: 300, Truck: 800}, Grace: 10 * time.Minute}

func newLot(t *testing.T, a Allocator, now func() time.Time, spots ...Spot) *Lot {
	t.Helper()
	l, err := New(spots, a, rates, now)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestNewRejectsBadInput(t *testing.T) {
	if _, err := New(nil, FirstFit{}, rates, nil); err == nil {
		t.Error("no spots: expected error")
	}
	if _, err := New([]Spot{{ID: "a"}, {ID: "a"}}, FirstFit{}, rates, nil); err == nil {
		t.Error("duplicate spot: expected error")
	}
}

func TestAllocators(t *testing.T) {
	free := []Spot{{ID: "truck", Size: Truck}, {ID: "car", Size: Car}, {ID: "moto", Size: Motorcycle}}
	tests := []struct {
		alloc Allocator
		size  Size
		want  int
	}{
		{FirstFit{}, Motorcycle, 0},
		{BestFit{}, Motorcycle, 2},
		{BestFit{}, Car, 1},
		{BestFit{}, Truck, 0},
	}
	for _, tt := range tests {
		if got := tt.alloc.Pick(Vehicle{Size: tt.size}, free); got != tt.want {
			t.Errorf("%T %v = %d, want %d", tt.alloc, tt.size, got, tt.want)
		}
	}
	if got := (BestFit{}).Pick(Vehicle{Size: Truck}, free[1:]); got != -1 {
		t.Errorf("truck with no truck bay = %d, want -1", got)
	}
}

func TestHourly(t *testing.T) {
	tests := []struct {
		stay time.Duration
		want int64
	}{
		{10 * time.Minute, 0},
		{11 * time.Minute, 300},
		{time.Hour, 300},
		{time.Hour + time.Second, 600},
	}
	for _, tt := range tests {
		if got := rates.Price(Car, tt.stay); got != tt.want {
			t.Errorf("%v = %d, want %d", tt.stay, got, tt.want)
		}
	}
}

func TestEnterAndExit(t *testing.T) {
	now := time.Unix(0, 0)
	l := newLot(t, BestFit{}, func() time.Time { return now }, Spot{ID: "c1", Size: Car})
	car := Vehicle{"KA-01", Car}
	tk, err := l.Enter(car)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Enter(car); !errors.Is(err, ErrAlreadyParked) {
		t.Errorf("same plate: %v", err)
	}
	if _, err := l.Enter(Vehicle{"KA-02", Car}); !errors.Is(err, ErrFull) {
		t.Errorf("full lot: %v", err)
	}
	now = now.Add(90 * time.Minute)
	r, err := l.Exit(tk.ID)
	if err != nil || r.Cents != 600 {
		t.Fatalf("receipt = %+v, %v", r, err)
	}
	if _, err := l.Exit(tk.ID); !errors.Is(err, ErrUnknownTicket) {
		t.Errorf("reused ticket: %v", err)
	}
	if _, err := l.Enter(car); err != nil {
		t.Errorf("spot not freed: %v", err)
	}
}

func TestConcurrentGatesNeverShareASpot(t *testing.T) {
	var spots []Spot
	for i := range 50 {
		spots = append(spots, Spot{ID: fmt.Sprint(i), Size: Car})
	}
	l := newLot(t, FirstFit{}, nil, spots...)
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		used = map[string]bool{}
		full int
	)
	for i := range 200 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tk, err := l.Enter(Vehicle{fmt.Sprint("P", i), Car})
			mu.Lock()
			defer mu.Unlock()
			if errors.Is(err, ErrFull) {
				full++
				return
			}
			if used[tk.Spot.ID] {
				t.Errorf("spot %s handed out twice", tk.Spot.ID)
			}
			used[tk.Spot.ID] = true
		}()
	}
	wg.Wait()
	if len(used) != 50 || full != 150 {
		t.Errorf("parked %d, refused %d", len(used), full)
	}
}
