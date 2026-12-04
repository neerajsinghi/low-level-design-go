// Package vendingmachine is a vending machine built with the State pattern:
// each state is a type that knows which actions are legal in it, so the
// machine has no switch over a status field.
package vendingmachine

import (
	"errors"
	"fmt"
	"sort"
	"sync"
)

var (
	// ErrNoSelection is returned when money arrives before a choice.
	ErrNoSelection = errors.New("vendingmachine: select a product first")
	// ErrInProgress is returned for a new selection during a purchase.
	ErrInProgress = errors.New("vendingmachine: purchase in progress, cancel first")
	// ErrSoldOut is returned for a product with no stock.
	ErrSoldOut = errors.New("vendingmachine: sold out")
	// ErrUnknownProduct is returned for a code the machine doesn't have.
	ErrUnknownProduct = errors.New("vendingmachine: unknown product")
	// ErrBadCoin is returned for a coin the machine doesn't accept.
	ErrBadCoin = errors.New("vendingmachine: coin not accepted")
	// ErrNoChange is returned when exact change can't be made. The coins
	// inserted so far are refunded.
	ErrNoChange = errors.New("vendingmachine: cannot make change, money refunded")
)

// Coins counts coins by denomination in cents.
type Coins map[int]int

// Total is the value in cents.
func (c Coins) Total() int {
	t := 0
	for d, n := range c {
		t += d * n
	}
	return t
}

func (c Coins) add(o Coins) {
	for d, n := range o {
		c[d] += n
	}
}

// Product is one slot in the machine.
type Product struct {
	Name  string
	Price int // cents
	Stock int
}

// Result is what falls out of the machine. Product is empty until paid for.
type Result struct {
	Product string
	Coins   Coins // change, or a refund
}

// state is the State pattern's interface: every action, in every state.
type state interface {
	selectProduct(m *Machine, code string) error
	insert(m *Machine, coin int) (Result, error)
	cancel(m *Machine) Coins
}

// Machine is safe for concurrent use.
type Machine struct {
	mu       sync.Mutex
	state    state
	products map[string]*Product
	float    Coins // coins available for change
	accepted map[int]bool
}

// New stocks a machine. The float's denominations, including those with a
// zero count, are the coins it accepts.
func New(products map[string]Product, float Coins) (*Machine, error) {
	m := &Machine{state: idle{}, products: map[string]*Product{}, float: Coins{}, accepted: map[int]bool{}}
	for code, p := range products {
		if p.Price <= 0 || p.Stock < 0 {
			return nil, fmt.Errorf("vendingmachine: bad price or stock for %q", code)
		}
		m.products[code] = &p
	}
	for d, n := range float {
		if d <= 0 || n < 0 {
			return nil, fmt.Errorf("vendingmachine: bad coin %d x%d", d, n)
		}
		m.accepted[d] = true
		m.float[d] = n
	}
	return m, nil
}

// Select chooses a product.
func (m *Machine) Select(code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state.selectProduct(m, code)
}

// Insert adds one coin. Once the price is covered it dispenses.
func (m *Machine) Insert(coin int) (Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state.insert(m, coin)
}

// Cancel abandons the purchase and returns the inserted coins.
func (m *Machine) Cancel() Coins {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state.cancel(m)
}

// Cash is the total value of coins kept in the machine.
func (m *Machine) Cash() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.float.Total()
}

// idle waits for a selection.
type idle struct{}

func (idle) selectProduct(m *Machine, code string) error {
	p, ok := m.products[code]
	if !ok {
		return ErrUnknownProduct
	}
	if p.Stock == 0 {
		return ErrSoldOut
	}
	m.state = &collecting{product: p, inserted: Coins{}}
	return nil
}

func (idle) insert(_ *Machine, coin int) (Result, error) {
	return Result{Coins: Coins{coin: 1}}, ErrNoSelection
}

func (idle) cancel(*Machine) Coins { return Coins{} }

// collecting has a product chosen and is waiting for enough money. The
// inserted coins live in the state, so leaving the state can't leak them.
type collecting struct {
	product  *Product
	inserted Coins
}

func (*collecting) selectProduct(*Machine, string) error { return ErrInProgress }

func (c *collecting) insert(m *Machine, coin int) (Result, error) {
	if !m.accepted[coin] {
		return Result{Coins: Coins{coin: 1}}, ErrBadCoin
	}
	c.inserted[coin]++
	due := c.inserted.Total() - c.product.Price
	if due < 0 {
		return Result{Coins: Coins{}}, nil
	}
	m.state = idle{}
	// Inserted coins may be used as change, so pool them first.
	pool := Coins{}
	pool.add(m.float)
	pool.add(c.inserted)
	change, ok := makeChange(pool, due)
	if !ok {
		return Result{Coins: c.inserted}, ErrNoChange
	}
	for d, n := range change {
		pool[d] -= n
	}
	m.float = pool
	c.product.Stock--
	return Result{Product: c.product.Name, Coins: change}, nil
}

func (c *collecting) cancel(m *Machine) Coins {
	m.state = idle{}
	return c.inserted
}

// makeChange finds the fewest coins from a limited supply that add up to
// amount. Greedy would be wrong: 30 from {25:1, 10:3} needs three 10s.
func makeChange(supply Coins, amount int) (Coins, bool) {
	denoms := make([]int, 0, len(supply))
	for d := range supply {
		denoms = append(denoms, d)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(denoms)))

	// best[a] is the fewest coins making a with the denominations seen so far.
	best := make([]Coins, amount+1)
	count := make([]int, amount+1)
	best[0] = Coins{}
	for _, d := range denoms {
		// Going down means best[a-k*d] doesn't include d yet.
		for a := amount; a >= d; a-- {
			for k := 1; k <= supply[d] && k*d <= a; k++ {
				prev := best[a-k*d]
				if prev == nil || (best[a] != nil && count[a] <= count[a-k*d]+k) {
					continue
				}
				next := Coins{d: k}
				next.add(prev)
				best[a], count[a] = next, count[a-k*d]+k
			}
		}
	}
	return best[amount], best[amount] != nil
}
