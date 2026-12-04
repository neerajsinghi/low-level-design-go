package adapter

import (
	"errors"
	"fmt"
	"testing"
)

func TestLegacy(t *testing.T) {
	a := Legacy{LegacyPay{Limit: 100}}
	if ref, err := a.Charge("c", 1005); err != nil || ref != "LP-c-10.05" {
		t.Errorf("got %q, %v", ref, err)
	}
	if _, err := a.Charge("c", 10001); !errors.Is(err, ErrDeclined) {
		t.Errorf("over limit: %v", err)
	}
	if _, err := a.Charge("c", -5); err == nil || errors.Is(err, ErrDeclined) {
		t.Errorf("negative: %v", err)
	}
}

func Example() {
	for _, c := range []Charger{
		Legacy{LegacyPay{Limit: 100}},
		ChargerFunc(func(string, int64) (string, error) { return "free-trial", nil }),
	} {
		fmt.Println(c.Charge("4242", 1999))
	}
	// Output:
	// LP-4242-19.99 <nil>
	// free-trial <nil>
}
