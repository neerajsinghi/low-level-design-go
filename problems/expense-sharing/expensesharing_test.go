package expensesharing

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"sync"
	"testing"
)

func TestSplitters(t *testing.T) {
	tests := []struct {
		name  string
		s     Splitter
		total int64
		want  map[string]int64 // nil means ErrBadSplit
	}{
		{"equal with leftover cent", Equal{"a", "b", "c"}, 100, map[string]int64{"a": 34, "b": 33, "c": 33}},
		{"weighted", Weighted{{"a", 70}, {"b", 30}}, 1000, map[string]int64{"a": 700, "b": 300}},
		{"exact", Exact{"a": 1, "b": 9}, 10, map[string]int64{"a": 1, "b": 9}},
		{"exact short", Exact{"a": 1}, 10, nil},
		{"exact negative", Exact{"a": -5, "b": 15}, 10, nil},
		{"nobody", Equal{}, 10, nil},
		{"duplicate", Equal{"a", "a"}, 10, nil},
		{"zero parts", Weighted{{"a", 0}}, 10, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.Split(tt.total)
			if tt.want == nil {
				if !errors.Is(err, ErrBadSplit) {
					t.Fatalf("err = %v", err)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, %v", got, err)
			}
		})
	}
}

type lossy struct{}

func (lossy) Split(int64) (map[string]int64, error) { return map[string]int64{"a": 1}, nil }

func TestAddRejectsSplitterThatLosesMoney(t *testing.T) {
	g := NewGroup()
	if err := g.Add("a", 100, lossy{}); !errors.Is(err, ErrBadSplit) {
		t.Errorf("err = %v", err)
	}
	if len(g.Balances()) != 0 {
		t.Error("failed Add changed the ledger")
	}
}

func TestSettleCollapsesAChain(t *testing.T) {
	g := NewGroup()
	_ = g.Add("b", 1000, Exact{"a": 1000}) // a owes b
	_ = g.Add("c", 1000, Exact{"b": 1000}) // b owes c
	want := []Transfer{{"a", "c", 1000}}
	if got := g.Settle(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSettleClearsRandomGroups(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for range 200 {
		n := 2 + rng.IntN(8)
		people := make(Equal, n)
		for i := range people {
			people[i] = fmt.Sprint("p", i)
		}
		g := NewGroup()
		for range 20 {
			if err := g.Add(people[rng.IntN(n)], 1+rng.Int64N(10_000), people); err != nil {
				t.Fatal(err)
			}
		}
		transfers := g.Settle()
		if len(transfers) > n-1 {
			t.Fatalf("%d transfers for %d people", len(transfers), n)
		}
		for _, tr := range transfers {
			if err := g.Pay(tr); err != nil {
				t.Fatal(err)
			}
		}
		for p, c := range g.Balances() {
			if c != 0 {
				t.Fatalf("%s left with %d", p, c)
			}
		}
	}
}

func TestConcurrentAddKeepsZeroSum(t *testing.T) {
	g := NewGroup()
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() { defer wg.Done(); _ = g.Add("a", 101, Equal{"a", "b", "c"}) }()
	}
	wg.Wait()
	var sum int64
	for _, c := range g.Balances() {
		sum += c
	}
	if sum != 0 || g.Balances()["a"] != 100*(101-34) {
		t.Errorf("balances = %v", g.Balances())
	}
}
