// Command example sends the same hall calls to two dispatchers and compares
// how long callers wait for a door to open.
package main

import (
	"fmt"
	"log"
	"math/rand/v2"

	"github.com/neerajsinghi/low-level-design-go/problems/elevator"
)

const floors, cars, calls = 20, 3, 200

func main() {
	for _, d := range []elevator.Dispatcher{&elevator.RoundRobin{}, elevator.Nearest{Floors: floors}} {
		fmt.Printf("%-22T average wait %.1f ticks\n", d, simulate(d))
	}
}

// simulate makes one call at a time and lets the ride finish before the next,
// so the result depends only on which car was sent.
func simulate(d elevator.Dispatcher) float64 {
	b, err := elevator.New(floors, cars, d)
	if err != nil {
		log.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(7, 7))
	total := 0
	for range calls {
		floor := rng.IntN(floors - 1)
		car, err := b.Call(floor, elevator.Up)
		if err != nil {
			log.Fatal(err)
		}
		for opened := false; !opened; total++ {
			for _, s := range b.Step() {
				opened = opened || s == (elevator.Stop{Car: car, Floor: floor})
			}
		}
		if err := b.Select(car, floor+1+rng.IntN(floors-floor-1)); err != nil {
			log.Fatal(err)
		}
		for b.Pending() > 0 {
			b.Step()
		}
	}
	return float64(total) / calls
}
