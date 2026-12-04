package vendingmachine

import (
	"errors"
	"reflect"
	"testing"
)

func newMachine(t *testing.T, float Coins) *Machine {
	t.Helper()
	m, err := New(map[string]Product{"A1": {"cola", 70, 1}, "B1": {"gum", 20, 5}}, float)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestPurchaseWithChange(t *testing.T) {
	m := newMachine(t, Coins{10: 3, 25: 0, 50: 0})
	if err := m.Select("A1"); err != nil {
		t.Fatal(err)
	}
	if r, err := m.Insert(50); err != nil || r.Product != "" {
		t.Fatalf("dispensed early: %+v %v", r, err)
	}
	r, err := m.Insert(50)
	if err != nil || r.Product != "cola" || !reflect.DeepEqual(r.Coins, Coins{10: 3}) {
		t.Fatalf("got %+v, %v", r, err)
	}
	if m.Cash() != 100 {
		t.Errorf("cash = %d, want 100", m.Cash())
	}
	if err := m.Select("A1"); !errors.Is(err, ErrSoldOut) {
		t.Errorf("sold out: %v", err)
	}
}

func TestIllegalActions(t *testing.T) {
	m := newMachine(t, Coins{10: 1})
	if r, err := m.Insert(10); !errors.Is(err, ErrNoSelection) || r.Coins.Total() != 10 {
		t.Errorf("insert while idle: %+v %v", r, err)
	}
	if err := m.Select("Z9"); !errors.Is(err, ErrUnknownProduct) {
		t.Errorf("unknown: %v", err)
	}
	if err := m.Select("B1"); err != nil {
		t.Fatal(err)
	}
	if err := m.Select("A1"); !errors.Is(err, ErrInProgress) {
		t.Errorf("second select: %v", err)
	}
	if r, err := m.Insert(3); !errors.Is(err, ErrBadCoin) || r.Coins.Total() != 3 {
		t.Errorf("bad coin: %+v %v", r, err)
	}
}

func TestCancelRefundsOnce(t *testing.T) {
	m := newMachine(t, Coins{10: 0})
	_ = m.Select("B1")
	_, _ = m.Insert(10)
	if got := m.Cancel().Total(); got != 10 {
		t.Errorf("refund = %d", got)
	}
	if got := m.Cancel().Total(); got != 0 {
		t.Errorf("second refund = %d", got)
	}
}

func TestNoChangeRefundsAndKeepsStock(t *testing.T) {
	m := newMachine(t, Coins{50: 0, 10: 0})
	_ = m.Select("B1")
	r, err := m.Insert(50)
	if !errors.Is(err, ErrNoChange) || r.Product != "" || r.Coins.Total() != 50 {
		t.Fatalf("got %+v, %v", r, err)
	}
	if m.Cash() != 0 || m.products["B1"].Stock != 5 {
		t.Errorf("cash %d, stock %d", m.Cash(), m.products["B1"].Stock)
	}
}

func TestMakeChange(t *testing.T) {
	tests := []struct {
		name   string
		supply Coins
		amount int
		want   Coins
		ok     bool
	}{
		{"nothing due", Coins{10: 1}, 0, Coins{}, true},
		{"greedy would fail", Coins{25: 1, 10: 3}, 30, Coins{10: 3}, true},
		{"fewest coins", Coins{25: 2, 10: 5, 5: 10}, 50, Coins{25: 2}, true},
		{"supply runs out", Coins{10: 2}, 30, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := makeChange(tt.supply, tt.amount)
			if ok != tt.ok || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v %v, want %v %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}
