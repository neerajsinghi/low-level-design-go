// Package tictactoe plays tic-tac-toe on an n by n board. A win is detected
// in O(1) per move from running line totals instead of rescanning the board,
// and players are an interface, so people and bots are interchangeable.
package tictactoe

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrIllegalMove is returned for a cell that is taken or off the board.
	ErrIllegalMove = errors.New("tictactoe: illegal move")
	// ErrGameOver is returned for a move after the game has ended.
	ErrGameOver = errors.New("tictactoe: game is over")
	// ErrNothingToUndo is returned by Undo on an empty board.
	ErrNothingToUndo = errors.New("tictactoe: nothing to undo")
)

// Mark is what a cell holds. X and O are +1 and -1 so that a line is won
// when its total reaches +n or -n.
type Mark int

const (
	O     Mark = -1
	Empty Mark = 0
	X     Mark = 1
)

func (m Mark) String() string { return [...]string{"O", ".", "X"}[m+1] }

// Move is a cell.
type Move struct{ Row, Col int }

// Game holds the rules and the board. It is not safe for concurrent use.
type Game struct {
	n          int
	cells      [][]Mark
	rows, cols []int
	diag, anti int
	history    []Move
	winner     Mark
}

// New returns an empty n by n board. X moves first.
func New(n int) (*Game, error) {
	if n < 3 {
		return nil, errors.New("tictactoe: board must be at least 3x3")
	}
	g := &Game{n: n, rows: make([]int, n), cols: make([]int, n), cells: make([][]Mark, n)}
	for i := range g.cells {
		g.cells[i] = make([]Mark, n)
	}
	return g, nil
}

// Turn is the mark that moves next.
func (g *Game) Turn() Mark {
	if len(g.history)%2 == 0 {
		return X
	}
	return O
}

// Winner is Empty until someone wins.
func (g *Game) Winner() Mark { return g.winner }

// Over reports a win or a full board.
func (g *Game) Over() bool { return g.winner != Empty || len(g.history) == g.n*g.n }

// Play makes a move for whoever's turn it is.
func (g *Game) Play(m Move) error {
	if g.Over() {
		return ErrGameOver
	}
	if m.Row < 0 || m.Col < 0 || m.Row >= g.n || m.Col >= g.n || g.cells[m.Row][m.Col] != Empty {
		return fmt.Errorf("%w: %v", ErrIllegalMove, m)
	}
	who := g.Turn()
	g.cells[m.Row][m.Col] = who
	g.history = append(g.history, m)
	g.count(m, int(who))
	for _, total := range []int{g.rows[m.Row], g.cols[m.Col], g.diag, g.anti} {
		if total == int(who)*g.n {
			g.winner = who
		}
	}
	return nil
}

// Undo takes back the last move, including a winning one.
func (g *Game) Undo() error {
	if len(g.history) == 0 {
		return ErrNothingToUndo
	}
	m := g.history[len(g.history)-1]
	g.history = g.history[:len(g.history)-1]
	g.count(m, -int(g.cells[m.Row][m.Col]))
	g.cells[m.Row][m.Col] = Empty
	g.winner = Empty
	return nil
}

func (g *Game) count(m Move, v int) {
	g.rows[m.Row] += v
	g.cols[m.Col] += v
	if m.Row == m.Col {
		g.diag += v
	}
	if m.Row+m.Col == g.n-1 {
		g.anti += v
	}
}

// Legal lists the empty cells in reading order.
func (g *Game) Legal() []Move {
	var out []Move
	for r, row := range g.cells {
		for c, m := range row {
			if m == Empty {
				out = append(out, Move{r, c})
			}
		}
	}
	return out
}

// String draws the board.
func (g *Game) String() string {
	var b strings.Builder
	for _, row := range g.cells {
		for _, m := range row {
			b.WriteString(m.String())
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// Player chooses moves. It must leave the game as it found it.
type Player interface {
	Next(g *Game) Move
}

// FirstFree plays the first empty cell.
type FirstFree struct{}

// Next implements Player.
func (FirstFree) Next(g *Game) Move { return g.Legal()[0] }

// Perfect searches every continuation (minimax with alpha-beta pruning). It
// never loses, but it is only practical on a 3x3 board.
type Perfect struct{}

// Next implements Player.
func (Perfect) Next(g *Game) Move {
	var best Move
	alpha := -2
	for _, m := range g.Legal() {
		_ = g.Play(m) // m came from Legal
		v := -negamax(g, -2, -alpha)
		_ = g.Undo()
		if v > alpha {
			best, alpha = m, v
		}
	}
	return best
}

// negamax scores the position for the side to move: 1 win, 0 draw, -1 loss.
func negamax(g *Game, alpha, beta int) int {
	if g.Over() {
		if g.Winner() != Empty {
			return -1 // the previous mover won
		}
		return 0
	}
	for _, m := range g.Legal() {
		_ = g.Play(m)
		v := -negamax(g, -beta, -alpha)
		_ = g.Undo()
		alpha = max(alpha, v)
		if alpha >= beta {
			break
		}
	}
	return alpha
}

// Run plays the game to the end and returns the winner, Empty for a draw.
func Run(g *Game, x, o Player) (Mark, error) {
	for !g.Over() {
		p := x
		if g.Turn() == O {
			p = o
		}
		if err := g.Play(p.Next(g)); err != nil {
			return Empty, err
		}
	}
	return g.Winner(), nil
}
