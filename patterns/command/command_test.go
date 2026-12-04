package command

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestFailedCommandLeavesNoTrace(t *testing.T) {
	var e Editor
	if err := e.Run(&Delete{At: 0, N: 1}); err == nil {
		t.Fatal("expected error")
	}
	if err := e.Undo(); !errors.Is(err, ErrNothing) {
		t.Errorf("undo: %v", err)
	}
}

func TestNewEditClearsRedo(t *testing.T) {
	var e Editor
	_ = e.Run(&Insert{0, "a"})
	_ = e.Undo()
	_ = e.Run(&Insert{0, "b"})
	if err := e.Redo(); !errors.Is(err, ErrNothing) || e.String() != "b" {
		t.Errorf("redo: %v, doc %q", err, e.String())
	}
}

func TestUndoAllThenRedoAll(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 5))
	var e Editor
	states := []string{""}
	for i := range 300 {
		n := len(e.String())
		var c Command = &Insert{rng.IntN(n + 1), fmt.Sprint(i)}
		if n > 5 && rng.IntN(2) == 0 {
			c = &Delete{At: rng.IntN(n - 3), N: 3}
		}
		if err := e.Run(c); err != nil {
			t.Fatal(err)
		}
		states = append(states, e.String())
	}
	for i := len(states) - 2; i >= 0; i-- {
		if err := e.Undo(); err != nil || e.String() != states[i] {
			t.Fatalf("undo to %d: %v", i, err)
		}
	}
	for i := 1; i < len(states); i++ {
		if err := e.Redo(); err != nil || e.String() != states[i] {
			t.Fatalf("redo to %d: %v", i, err)
		}
	}
}

func Example() {
	var e Editor
	_ = e.Run(&Insert{0, "hello world"})
	_ = e.Run(&Delete{At: 5, N: 6})
	fmt.Println(&e)
	_ = e.Undo()
	fmt.Println(&e)
	_ = e.Redo()
	fmt.Println(&e)
	// Output:
	// hello
	// hello world
	// hello
}
