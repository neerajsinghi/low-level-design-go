// Command example settles up after a weekend trip.
package main

import (
	"fmt"
	"log"

	es "github.com/neerajsinghi/low-level-design-go/problems/expense-sharing"
)

func main() {
	g := es.NewGroup()
	add := func(what, payer string, cents int64, s es.Splitter) {
		if err := g.Add(payer, cents, s); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-6s paid %6d for %s (%T)\n", payer, cents, what, s)
	}
	add("cabin", "asha", 30000, es.Equal{"asha", "ben", "chen"})
	add("dinner", "ben", 10000, es.Equal{"asha", "ben", "chen"})
	add("fuel", "chen", 5000, es.Weighted{{Person: "asha", Parts: 50}, {Person: "ben", Parts: 50}})
	if err := g.Add("ben", 900, es.Exact{"asha": 400, "ben": 400}); err != nil {
		fmt.Println("rejected:", err)
	}
	b := g.Balances()
	for _, p := range []string{"asha", "ben", "chen"} {
		fmt.Printf("%-6s net %+d\n", p, b[p])
	}
	for _, t := range g.Settle() {
		fmt.Printf("%s pays %s %d\n", t.From, t.To, t.Cents)
	}
}
