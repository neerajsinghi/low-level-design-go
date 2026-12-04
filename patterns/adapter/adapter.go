// Package adapter makes a third-party payment client fit the interface the
// application wants, translating units, errors and calling style at the edge.
package adapter

import (
	"errors"
	"fmt"
)

// ErrDeclined is the application's own error.
var ErrDeclined = errors.New("adapter: payment declined")

// Charger is the interface the application defines and depends on.
type Charger interface {
	Charge(card string, cents int64) (receipt string, err error)
}

// LegacyPay stands in for a vendor SDK we can't change: it takes a decimal
// string, puts its arguments in the opposite order and reports failure with a code.
type LegacyPay struct{ Limit float64 }

// MakePayment returns code 0 for success and 51 for a declined card.
func (l LegacyPay) MakePayment(amount, card string) (code int, ref string) {
	var v float64
	if _, err := fmt.Sscanf(amount, "%f", &v); err != nil {
		return 99, ""
	}
	if v > l.Limit {
		return 51, ""
	}
	return 0, "LP-" + card + "-" + amount
}

// Legacy adapts LegacyPay to Charger.
type Legacy struct{ Client LegacyPay }

// Charge implements Charger.
func (a Legacy) Charge(card string, cents int64) (string, error) {
	if cents <= 0 {
		return "", errors.New("adapter: amount must be positive")
	}
	code, ref := a.Client.MakePayment(fmt.Sprintf("%d.%02d", cents/100, cents%100), card)
	switch code {
	case 0:
		return ref, nil
	case 51:
		return "", ErrDeclined
	default:
		return "", fmt.Errorf("adapter: vendor code %d", code)
	}
}

// ChargerFunc adapts a plain function, as http.HandlerFunc does.
type ChargerFunc func(card string, cents int64) (string, error)

// Charge implements Charger.
func (f ChargerFunc) Charge(card string, cents int64) (string, error) { return f(card, cents) }
