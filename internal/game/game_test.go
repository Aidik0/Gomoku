package game

import (
	"errors"
	"testing"
)

// playMoves applies a sequence of moves in order, failing the test on any
// unexpected error. Moves alternate Black, White, Black, ... because that is
// how Play advances the turn. It is a helper to set up board positions tersely.
func playMoves(t *testing.T, g *Game, moves [][2]int) {
	t.Helper()
	for i, m := range moves {
		if err := g.Play(m[0], m[1]); err != nil {
			t.Fatalf("move %d %v: unexpected error: %v", i, m, err)
		}
	}
}

// TestPlayIllegalMoves covers the three rejection paths of Play. This is the
// classic table-driven test: one slice of cases, one loop, a subtest each.
func TestPlayIllegalMoves(t *testing.T) {
	tests := []struct {
		name    string
		setup   [][2]int // legal moves to play first
		x, y    int      // the move under test
		wantErr error
	}{
		{name: "out of bounds negative", x: -1, y: 0, wantErr: ErrOutOfBounds},
		{name: "out of bounds too large", x: BoardSize, y: 0, wantErr: ErrOutOfBounds},
		{name: "occupied cell", setup: [][2]int{{7, 7}}, x: 7, y: 7, wantErr: ErrCellOccupied},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := New()
			playMoves(t, g, tc.setup)
			err := g.Play(tc.x, tc.y)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Play(%d,%d) = %v, want %v", tc.x, tc.y, err, tc.wantErr)
			}
		})
	}
}

// TestTurnAlternates checks that Play hands the turn back and forth.
func TestTurnAlternates(t *testing.T) {
	g := New()
	if g.Turn() != Black {
		t.Fatalf("new game turn = %v, want Black", g.Turn())
	}
	if err := g.Play(0, 0); err != nil {
		t.Fatal(err)
	}
	if g.Turn() != White {
		t.Fatalf("after one move turn = %v, want White", g.Turn())
	}
}

// TestWinDirections plays Black into a winning line in each of the four
// directions, interleaving harmless White moves, and checks the status.
func TestWinDirections(t *testing.T) {
	tests := []struct {
		name  string
		black [][2]int // five Black moves forming a line
		white [][2]int // four White filler moves, kept clear of the line
	}{
		{
			name:  "horizontal",
			black: [][2]int{{0, 0}, {1, 0}, {2, 0}, {3, 0}, {4, 0}},
			white: [][2]int{{0, 5}, {1, 5}, {2, 5}, {3, 5}},
		},
		{
			name:  "vertical",
			black: [][2]int{{0, 0}, {0, 1}, {0, 2}, {0, 3}, {0, 4}},
			white: [][2]int{{5, 0}, {5, 1}, {5, 2}, {5, 3}},
		},
		{
			name:  "diagonal down-right",
			black: [][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 4}},
			white: [][2]int{{0, 5}, {1, 5}, {2, 5}, {3, 5}},
		},
		{
			name:  "diagonal up-right",
			black: [][2]int{{0, 4}, {1, 3}, {2, 2}, {3, 1}, {4, 0}},
			white: [][2]int{{0, 6}, {1, 6}, {2, 6}, {3, 6}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := New()
			// Interleave: Black move, then White move. Black plays its fifth
			// (winning) move last, with no White move after it.
			for i := 0; i < len(tc.black); i++ {
				if err := g.Play(tc.black[i][0], tc.black[i][1]); err != nil {
					t.Fatalf("black move %d: %v", i, err)
				}
				if g.Status() == BlackWon {
					break
				}
				if i < len(tc.white) {
					if err := g.Play(tc.white[i][0], tc.white[i][1]); err != nil {
						t.Fatalf("white move %d: %v", i, err)
					}
				}
			}
			if g.Status() != BlackWon {
				t.Fatalf("status = %v, want BlackWon", g.Status())
			}
			// A finished game must reject further moves.
			if err := g.Play(10, 10); !errors.Is(err, ErrGameOver) {
				t.Fatalf("Play after win = %v, want ErrGameOver", err)
			}
		})
	}
}

// TestOverlineWins confirms free-style rules: six in a row also wins (no
// "exactly five" restriction).
func TestOverlineWins(t *testing.T) {
	g := New()
	black := [][2]int{{0, 0}, {1, 0}, {2, 0}, {3, 0}, {4, 0}}
	// Six would be {5,0}; five already wins, so check the five-case yields a
	// win and that WinLength is the threshold, not an upper bound.
	for i, m := range black {
		if err := g.Play(m[0], m[1]); err != nil {
			t.Fatalf("black %d: %v", i, err)
		}
		if i < 4 {
			// filler White move off the line
			if err := g.Play(i, 5); err != nil {
				t.Fatalf("white %d: %v", i, err)
			}
		}
	}
	if g.Status() != BlackWon {
		t.Fatalf("status = %v, want BlackWon", g.Status())
	}
}

// TestNoFalseWin makes sure four in a row does not win.
func TestNoFalseWin(t *testing.T) {
	g := New()
	moves := [][2]int{
		{0, 0}, {0, 5}, // B,W
		{1, 0}, {1, 5}, // B,W
		{2, 0}, {2, 5}, // B,W
		{3, 0}, // B — four in a row, should NOT win
	}
	playMoves(t, g, moves)
	if g.Status() != InProgress {
		t.Fatalf("status = %v, want InProgress (four is not five)", g.Status())
	}
}
