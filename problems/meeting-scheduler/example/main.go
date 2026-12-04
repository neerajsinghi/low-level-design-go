// Command example books a morning of meetings into two rooms.
package main

import (
	"fmt"
	"log"
	"time"

	ms "github.com/neerajsinghi/low-level-design-go/problems/meeting-scheduler"
)

func main() {
	s, err := ms.New(ms.Room{Name: "booth", Seats: 2}, ms.Room{Name: "boardroom", Seats: 10})
	if err != nil {
		log.Fatal(err)
	}
	nine := time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)
	at := func(from, to int) ms.Slot {
		return ms.Slot{Start: nine.Add(time.Duration(from) * time.Minute), End: nine.Add(time.Duration(to) * time.Minute)}
	}
	book := func(title string, people int, slot ms.Slot) {
		b, err := s.Book(title, people, slot)
		if err != nil {
			fmt.Printf("%-9s %s  %v\n", title, slot.Start.Format("15:04"), err)
			return
		}
		fmt.Printf("%-9s %s  %s\n", title, slot.Start.Format("15:04"), b.Room)
	}
	book("1:1", 2, at(0, 30))
	book("interview", 2, at(0, 60)) // booth is taken, so it gets the boardroom
	book("planning", 6, at(30, 90)) // boardroom is busy until 10:00
	next, err := s.NextFree(6, time.Hour, at(0, 480))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("next hour for 6 people:", next.Start.Format("15:04"))
	book("planning", 6, next)
}
