package solid

import (
	"errors"
	"fmt"
	"testing"
)

var inv = Invoice{ID: "A1", Lines: []Line{{"desk", 1, 20000}, {"lamp", 2, 1500}}}

func TestTotal(t *testing.T) {
	tests := []struct {
		name string
		adj  []Adjustment
		want int64
	}{
		{"none", nil, 23000},
		{"percent then flat", []Adjustment{PercentOff(10), FlatOff(700)}, 20000},
		{"flat then percent", []Adjustment{FlatOff(700), PercentOff(10)}, 20070},
		{"never negative", []Adjustment{FlatOff(99999)}, 0},
	}
	for _, tt := range tests {
		if got := Total(inv, tt.adj...); got != tt.want {
			t.Errorf("%s = %d, want %d", tt.name, got, tt.want)
		}
	}
}

// silent breaks the contract by hiding "not found".
type silent struct{ Memory }

func (s silent) Read(id string) (Invoice, error) { i, _ := s.Memory.Read(id); return i, nil }

func TestReaderContract(t *testing.T) {
	m := Memory{inv.ID: inv}
	if err := CheckReader(m, "A1", "nope"); err != nil {
		t.Error(err)
	}
	if err := CheckReader(silent{m}, "A1", "nope"); err == nil {
		t.Error("the contract check missed a bad implementation")
	}
}

func TestBiller(t *testing.T) {
	if _, err := (Biller{Memory{}}).Due("A1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v", err)
	}
}

func ExampleBiller() {
	store := Memory{}
	_ = store.Write(inv)
	due, err := Biller{store}.Due("A1", PercentOff(10))
	fmt.Print(Text(inv))
	fmt.Println(due, err)
	// Output:
	// Invoice A1
	// 1 x desk @ 20000
	// 2 x lamp @ 1500
	// 20700 <nil>
}
