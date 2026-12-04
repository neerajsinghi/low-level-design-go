// Package command turns edits into values that can be applied and reversed,
// which is what makes undo and redo possible.
package command

import (
	"errors"
	"fmt"
)

// ErrNothing is returned by Undo and Redo when there is nothing to do.
var ErrNothing = errors.New("command: nothing to undo or redo")

// Command is a reversible edit to a document.
type Command interface {
	Do(doc string) (string, error)
	Undo(doc string) string
}

// Insert adds text at a byte offset.
type Insert struct {
	At   int
	Text string
}

// Do implements Command.
func (c *Insert) Do(doc string) (string, error) {
	if c.At < 0 || c.At > len(doc) {
		return doc, fmt.Errorf("command: insert at %d of %d", c.At, len(doc))
	}
	return doc[:c.At] + c.Text + doc[c.At:], nil
}

// Undo implements Command.
func (c *Insert) Undo(doc string) string { return doc[:c.At] + doc[c.At+len(c.Text):] }

// Delete removes N bytes at an offset and remembers them for Undo.
type Delete struct {
	At, N   int
	removed string
}

// Do implements Command.
func (c *Delete) Do(doc string) (string, error) {
	if c.At < 0 || c.N < 0 || c.At+c.N > len(doc) {
		return doc, fmt.Errorf("command: delete %d at %d of %d", c.N, c.At, len(doc))
	}
	c.removed = doc[c.At : c.At+c.N]
	return doc[:c.At] + doc[c.At+c.N:], nil
}

// Undo implements Command.
func (c *Delete) Undo(doc string) string { return doc[:c.At] + c.removed + doc[c.At:] }

// Editor runs commands and keeps the history. It is not safe for concurrent
// use.
type Editor struct {
	doc          string
	done, undone []Command
}

// String is the current document.
func (e *Editor) String() string { return e.doc }

// Run applies a command. A failed command leaves no trace, and a successful
// one discards the redo history, which no longer applies.
func (e *Editor) Run(c Command) error {
	doc, err := c.Do(e.doc)
	if err != nil {
		return err
	}
	e.doc, e.done, e.undone = doc, append(e.done, c), nil
	return nil
}

// Undo reverses the last command.
func (e *Editor) Undo() error {
	if len(e.done) == 0 {
		return ErrNothing
	}
	c := e.done[len(e.done)-1]
	e.done = e.done[:len(e.done)-1]
	e.doc = c.Undo(e.doc)
	e.undone = append(e.undone, c)
	return nil
}

// Redo reapplies the last undone command.
func (e *Editor) Redo() error {
	if len(e.undone) == 0 {
		return ErrNothing
	}
	c := e.undone[len(e.undone)-1]
	doc, err := c.Do(e.doc)
	if err != nil {
		return err
	}
	e.undone = e.undone[:len(e.undone)-1]
	e.doc, e.done = doc, append(e.done, c)
	return nil
}
