// Command example pits a naive player against a perfect one.
package main

import (
	"fmt"
	"log"

	ttt "github.com/neerajsinghi/low-level-design-go/problems/tic-tac-toe"
)

func main() {
	games := []struct {
		name string
		x, o ttt.Player
	}{
		{"first-free (X) vs perfect (O)", ttt.FirstFree{}, ttt.Perfect{}},
		{"perfect (X) vs perfect (O)", ttt.Perfect{}, ttt.Perfect{}},
	}
	for _, match := range games {
		g, err := ttt.New(3)
		if err != nil {
			log.Fatal(err)
		}
		winner, err := ttt.Run(g, match.x, match.o)
		if err != nil {
			log.Fatal(err)
		}
		result := winner.String() + " wins"
		if winner == ttt.Empty {
			result = "draw"
		}
		fmt.Printf("%s: %s\n%v\n", match.name, result, g)
	}
}
