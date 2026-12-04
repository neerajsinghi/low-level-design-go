// Package chainofresponsibility passes a request along a list of handlers
// until one of them decides. Here the request is an expense approval.
package chainofresponsibility

import "errors"

// ErrUnhandled is returned when no handler decides. Failing closed matters:
// an expense nobody reviewed must not count as approved.
var ErrUnhandled = errors.New("chainofresponsibility: nobody could decide")

// Expense is the request.
type Expense struct {
	Cents      int64
	HasReceipt bool
}

// Decision is the outcome.
type Decision struct {
	Approved bool
	By       string
}

// Handler decides, or returns false to pass the request on.
type Handler func(Expense) (Decision, bool)

// Chain is an ordered list of handlers.
type Chain []Handler

// Decide returns the first decision made.
func (c Chain) Decide(e Expense) (Decision, error) {
	for _, h := range c {
		if d, ok := h(e); ok {
			return d, nil
		}
	}
	return Decision{}, ErrUnhandled
}

// RequireReceipt rejects expenses over a limit that have no receipt.
func RequireReceipt(over int64) Handler {
	return func(e Expense) (Decision, bool) {
		return Decision{false, "receipt policy"}, e.Cents > over && !e.HasReceipt
	}
}

// Approver approves anything up to a limit and passes on the rest.
func Approver(name string, limit int64) Handler {
	return func(e Expense) (Decision, bool) {
		return Decision{true, name}, e.Cents <= limit
	}
}
