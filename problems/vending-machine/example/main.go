// Command example walks a vending machine through a sale, a cancellation and
// a sale it must refuse because it can't make change.
package main

import (
	"fmt"
	"log"

	vm "github.com/neerajsinghi/low-level-design-go/problems/vending-machine"
)

func main() {
	m, err := vm.New(map[string]vm.Product{
		"A1": {Name: "cola", Price: 70, Stock: 5},
		"B1": {Name: "gum", Price: 20, Stock: 5},
	}, vm.Coins{10: 3, 25: 1, 50: 0})
	if err != nil {
		log.Fatal(err)
	}
	buy := func(code string, coins ...int) {
		fmt.Printf("select %s: %v\n", code, m.Select(code))
		for _, c := range coins {
			r, err := m.Insert(c)
			fmt.Printf("  insert %d -> product=%q coins=%v err=%v\n", c, r.Product, r.Coins, err)
		}
	}
	buy("A1", 50, 50) // 30 change: three 10s, although a 25 is available
	buy("A1", 50)
	fmt.Printf("cancel -> %v\n", m.Cancel())
	buy("B1", 50) // 30 change is now impossible
	fmt.Printf("cash in machine: %d\n", m.Cash())
}
