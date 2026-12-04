// Package expensesharing splits group expenses and works out who should pay
// whom. Money is int64 cents, and every split adds up to the exact total.
package expensesharing

import (
	"errors"
	"fmt"
	"sort"
	"sync"
)

// ErrBadSplit is wrapped by every error about a split that doesn't add up.
var ErrBadSplit = errors.New("expensesharing: invalid split")

// Splitter divides a total into what each person owes. The shares must add
// up to total.
type Splitter interface {
	Split(total int64) (map[string]int64, error)
}

// Equal splits evenly. Leftover cents go to the first people in the list.
type Equal []string

// Split implements Splitter.
func (e Equal) Split(total int64) (map[string]int64, error) {
	w := make([]Weight, len(e))
	for i, p := range e {
		w[i] = Weight{p, 1}
	}
	return Weighted(w).Split(total)
}

// Exact gives each person's share in cents.
type Exact map[string]int64

// Split implements Splitter.
func (e Exact) Split(total int64) (map[string]int64, error) {
	out := make(map[string]int64, len(e))
	var sum int64
	for p, c := range e {
		if c < 0 {
			return nil, fmt.Errorf("%w: negative share for %s", ErrBadSplit, p)
		}
		out[p] = c
		sum += c
	}
	if sum != total {
		return nil, fmt.Errorf("%w: shares add up to %d, not %d", ErrBadSplit, sum, total)
	}
	return out, nil
}

// Weight is one person's portion of a Weighted split.
type Weight struct {
	Person string
	Parts  int64
}

// Weighted splits in proportion to parts, which covers percentages (parts
// out of 100) and "two adults and a child" alike.
type Weighted []Weight

// Split implements Splitter.
func (w Weighted) Split(total int64) (map[string]int64, error) {
	var parts int64
	out := make(map[string]int64, len(w))
	for _, x := range w {
		if _, dup := out[x.Person]; dup || x.Parts <= 0 {
			return nil, fmt.Errorf("%w: duplicate person or non-positive parts for %q", ErrBadSplit, x.Person)
		}
		out[x.Person] = 0
		parts += x.Parts
	}
	if parts == 0 {
		return nil, fmt.Errorf("%w: nobody to split between", ErrBadSplit)
	}
	left := total
	for _, x := range w {
		out[x.Person] = total * x.Parts / parts
		left -= out[x.Person]
	}
	for i := 0; left > 0; i++ { // fewer leftover cents than people
		out[w[i].Person]++
		left--
	}
	return out, nil
}

// Transfer is a payment from one person to another.
type Transfer struct {
	From, To string
	Cents    int64
}

// Group tracks net balances. It is safe for concurrent use.
type Group struct {
	mu  sync.Mutex
	net map[string]int64 // positive: is owed money
}

// NewGroup returns an empty group.
func NewGroup() *Group { return &Group{net: map[string]int64{}} }

// Add records that payer paid total, to be shared according to s. Nothing
// changes if the split is invalid.
func (g *Group) Add(payer string, total int64, s Splitter) error {
	if payer == "" || total <= 0 {
		return fmt.Errorf("%w: need a payer and a positive total", ErrBadSplit)
	}
	shares, err := s.Split(total)
	if err != nil {
		return err
	}
	var sum int64
	for _, c := range shares {
		sum += c
	}
	if sum != total { // don't trust custom splitters with the ledger
		return fmt.Errorf("%w: %T lost %d cents", ErrBadSplit, s, total-sum)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.net[payer] += total
	for p, c := range shares {
		g.net[p] -= c
	}
	return nil
}

// Pay records a settlement.
func (g *Group) Pay(t Transfer) error {
	if t.Cents <= 0 || t.From == t.To {
		return errors.New("expensesharing: payment must be positive and between two people")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.net[t.From] += t.Cents
	g.net[t.To] -= t.Cents
	return nil
}

// Balances returns everyone's net position. The values always add up to 0.
func (g *Group) Balances() map[string]int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make(map[string]int64, len(g.net))
	for p, c := range g.net {
		out[p] = c
	}
	return out
}

// Settle suggests transfers that clear every balance, using at most n-1 of
// them for n people. It repeatedly matches the largest debtor with the
// largest creditor, which is short but not always the minimum.
func (g *Group) Settle() []Transfer {
	type entry struct {
		name  string
		cents int64
	}
	var owed, owes []entry
	for p, c := range g.Balances() {
		if c > 0 {
			owed = append(owed, entry{p, c})
		} else if c < 0 {
			owes = append(owes, entry{p, -c})
		}
	}
	largestFirst := func(s []entry) {
		sort.Slice(s, func(i, j int) bool {
			if s[i].cents != s[j].cents {
				return s[i].cents > s[j].cents
			}
			return s[i].name < s[j].name
		})
	}
	var out []Transfer
	for len(owes) > 0 && len(owed) > 0 {
		largestFirst(owed)
		largestFirst(owes)
		c := min(owes[0].cents, owed[0].cents)
		out = append(out, Transfer{owes[0].name, owed[0].name, c})
		owes[0].cents -= c
		owed[0].cents -= c
		if owes[0].cents == 0 {
			owes = owes[1:]
		}
		if owed[0].cents == 0 {
			owed = owed[1:]
		}
	}
	return out
}
