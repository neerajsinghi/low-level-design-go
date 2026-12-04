// Command example parks the same arrivals under two allocation strategies.
package main

import (
	"fmt"
	"log"
	"time"

	parkinglot "github.com/neerajsinghi/low-level-design-go/problems/parking-lot"
)

func main() {
	spots := []parkinglot.Spot{
		{ID: "L1-truck", Level: 1, Size: parkinglot.Truck},
		{ID: "L1-car", Level: 1, Size: parkinglot.Car},
		{ID: "L2-moto", Level: 2, Size: parkinglot.Motorcycle},
	}
	arrivals := []parkinglot.Vehicle{
		{Plate: "MOTO-1", Size: parkinglot.Motorcycle},
		{Plate: "CAR-1", Size: parkinglot.Car},
		{Plate: "TRUCK-1", Size: parkinglot.Truck},
	}
	price := parkinglot.Hourly{
		Rates: map[parkinglot.Size]int64{parkinglot.Motorcycle: 100, parkinglot.Car: 300, parkinglot.Truck: 800},
		Grace: 10 * time.Minute,
	}
	for _, alloc := range []parkinglot.Allocator{parkinglot.FirstFit{}, parkinglot.BestFit{}} {
		fmt.Printf("== %T\n", alloc)
		now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
		lot, err := parkinglot.New(spots, alloc, price, func() time.Time { return now })
		if err != nil {
			log.Fatal(err)
		}
		var tickets []parkinglot.Ticket
		for _, v := range arrivals {
			t, err := lot.Enter(v)
			if err != nil {
				fmt.Printf("%-8s turned away: %v\n", v.Plate, err)
				continue
			}
			fmt.Printf("%-8s -> %s\n", v.Plate, t.Spot.ID)
			tickets = append(tickets, t)
		}
		now = now.Add(2*time.Hour + 5*time.Minute)
		for _, t := range tickets {
			r, err := lot.Exit(t.ID)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("%-8s pays $%d.%02d for %v\n", t.Vehicle.Plate, r.Cents/100, r.Cents%100, r.Left.Sub(t.Entered))
		}
	}
}
