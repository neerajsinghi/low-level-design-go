package chainofresponsibility

import (
	"errors"
	"fmt"
	"testing"
)

var chain = Chain{RequireReceipt(2500), Approver("team lead", 50_000), Approver("director", 500_000)}

func TestUnhandledIsNotApproved(t *testing.T) {
	d, err := chain.Decide(Expense{Cents: 500_001, HasReceipt: true})
	if !errors.Is(err, ErrUnhandled) || d.Approved {
		t.Errorf("got %+v, %v", d, err)
	}
	if _, err := (Chain{}).Decide(Expense{}); !errors.Is(err, ErrUnhandled) {
		t.Errorf("empty chain: %v", err)
	}
}

func TestOrderIsPolicy(t *testing.T) {
	e := Expense{Cents: 10_000}
	receiptLast := Chain{chain[1], chain[2], chain[0]}
	if d, _ := chain.Decide(e); d.Approved {
		t.Error("receipt rule should run first")
	}
	if d, _ := receiptLast.Decide(e); !d.Approved {
		t.Error("with the receipt rule last, the lead approves before it runs")
	}
}

func Example() {
	for _, e := range []Expense{{1200, false}, {9000, false}, {90_000, true}} {
		d, _ := chain.Decide(e)
		fmt.Println(e.Cents, d.Approved, d.By)
	}
	// Output:
	// 1200 true team lead
	// 9000 false receipt policy
	// 90000 true director
}
