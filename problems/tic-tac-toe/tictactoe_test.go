package tictactoe

import (
	"errors"
	"math/rand/v2"
	"testing"
)

func play(t *testing.T, n int, moves ...Move) *Game {
	t.Helper()
	g, err := New(n)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range moves {
		if err := g.Play(m); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func TestWins(t *testing.T) {
	tests := []struct {
		name  string
		moves []Move
		want  Mark
	}{
		{"row", []Move{{0, 0}, {1, 0}, {0, 1}, {1, 1}, {0, 2}}, X},
		{"column for O", []Move{{0, 0}, {0, 1}, {0, 2}, {1, 1}, {2, 2}, {2, 1}}, O},
		{"diagonal", []Move{{0, 0}, {0, 1}, {1, 1}, {0, 2}, {2, 2}}, X},
		{"anti-diagonal", []Move{{0, 2}, {0, 1}, {1, 1}, {0, 0}, {2, 0}}, X},
		{"draw", []Move{{0, 0}, {1, 1}, {2, 2}, {0, 1}, {2, 1}, {2, 0}, {0, 2}, {1, 2}, {1, 0}}, Empty},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := play(t, 3, tt.moves...)
			if !g.Over() || g.Winner() != tt.want {
				t.Errorf("over %v, winner %v\n%v", g.Over(), g.Winner(), g)
			}
			if err := g.Play(Move{0, 0}); !errors.Is(err, ErrGameOver) {
				t.Errorf("move after the end: %v", err)
			}
		})
	}
}

func TestIllegalMoves(t *testing.T) {
	g := play(t, 3, Move{0, 0})
	for _, m := range []Move{{0, 0}, {-1, 0}, {0, 3}} {
		if err := g.Play(m); !errors.Is(err, ErrIllegalMove) {
			t.Errorf("%v: %v", m, err)
		}
	}
	if g.Turn() != O {
		t.Error("an illegal move used up the turn")
	}
}

func TestUndo(t *testing.T) {
	g := play(t, 3, Move{0, 0}, Move{1, 0}, Move{0, 1}, Move{1, 1}, Move{0, 2})
	if err := g.Undo(); err != nil || g.Over() || g.Turn() != X {
		t.Fatalf("undo of a win: %v, over %v, turn %v", err, g.Over(), g.Turn())
	}
	if err := g.Play(Move{0, 2}); err != nil || g.Winner() != X {
		t.Error("replaying the winning move should win again")
	}
	if err := play(t, 3).Undo(); !errors.Is(err, ErrNothingToUndo) {
		t.Errorf("empty undo: %v", err)
	}
}

type random struct{ rng *rand.Rand }

func (r random) Next(g *Game) Move { l := g.Legal(); return l[r.rng.IntN(len(l))] }

func TestPerfectNeverLoses(t *testing.T) {
	if w, err := Run(play(t, 3), Perfect{}, Perfect{}); err != nil || w != Empty {
		t.Errorf("perfect vs perfect = %v, %v; want a draw", w, err)
	}
	r := random{rand.New(rand.NewPCG(1, 1))}
	for range 20 {
		if w, _ := Run(play(t, 3), Perfect{}, r); w == O {
			t.Fatal("Perfect lost as X")
		}
		if w, _ := Run(play(t, 3), r, Perfect{}); w == X {
			t.Fatal("Perfect lost as O")
		}
	}
}

// The O(1) totals must agree with a full scan of the board.
func TestWinnerMatchesFullScan(t *testing.T) {
	r := random{rand.New(rand.NewPCG(2, 2))}
	for range 500 {
		g := play(t, 4)
		for !g.Over() {
			_ = g.Play(r.Next(g))
			if got, want := g.Winner(), scan(g); got != want {
				t.Fatalf("winner %v, scan %v\n%v", got, want, g)
			}
		}
	}
}

func scan(g *Game) Mark {
	n := g.n
	for _, who := range []Mark{X, O} {
		d, a := true, true
		for i := range n {
			r, c := true, true
			for j := range n {
				r = r && g.cells[i][j] == who
				c = c && g.cells[j][i] == who
			}
			if r || c {
				return who
			}
			d = d && g.cells[i][i] == who
			a = a && g.cells[i][n-1-i] == who
		}
		if d || a {
			return who
		}
	}
	return Empty
}
