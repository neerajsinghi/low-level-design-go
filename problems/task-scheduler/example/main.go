// Command example drives a scheduler through a simulated minute.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	ts "github.com/neerajsinghi/low-level-design-go/problems/task-scheduler"
)

func main() {
	start := time.Unix(0, 0)
	now := start
	s, err := ts.New(1, func() time.Time { return now }, func(r ts.Result) {
		fmt.Printf("t=%2.0fs job %d (due %2.0fs) err=%v\n", now.Sub(start).Seconds(), r.ID, r.Due.Sub(start).Seconds(), r.Err)
	})
	if err != nil {
		log.Fatal(err)
	}
	ok := func(context.Context) error { return nil }
	heartbeat, _ := s.Every(10*time.Second, ok)
	_, _ = s.At(start.Add(15*time.Second), func(context.Context) error { return errors.New("smtp down") })
	_, _ = s.At(start.Add(25*time.Second), func(context.Context) error { panic("nil map") })

	ctx := context.Background()
	for _, at := range []int{10, 15, 20, 25, 48, 50} { // asleep from 25s to 48s
		now = start.Add(time.Duration(at) * time.Second)
		s.RunDue(ctx)
	}
	fmt.Println("cancel heartbeat:", s.Cancel(heartbeat))
	now = start.Add(time.Minute)
	fmt.Println("jobs run at 60s:", s.RunDue(ctx))
}
