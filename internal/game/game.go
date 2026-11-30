// Package game holds the pure Gomoku engine: the rules of the game and nothing
// else. It knows nothing about HTTP, JSON, WebSockets, or players-as-network-
// connections. That isolation is deliberate — the same engine drives the local
// hotseat version and the online version, and it can be tested on its own.
package game

import "errors"

// BoardSize is the side length of the (square) board. Free-style Gomoku is
// traditionally played on 15x15. It is a constant so the rest of the code never
// hard-codes "15"; change it here and everything adapts.
const BoardSize = 15

// WinLength is how many stones in an unbroken line are needed to win. "Free-
// style" means five-or-more counts (an overline of six also wins).
const WinLength = 5

// Stone is the content of a single board cell. We use a small integer type
// rather than a string so the board stays compact and comparisons are cheap.
type Stone uint8

const (
	// Empty is the zero value, so a freshly-declared board is all-empty for
	// free — no initialization loop needed.
	Empty Stone = iota
	Black
	White
)

// Status describes where the game is in its lifecycle.
type Status uint8

const (
	InProgress Status = iota
	BlackWon
	WhiteWon
	Draw
)

// These errors are returned by Play for illegal moves. Callers (the server
// layer) can compare against them with errors.Is to decide how to respond —
// e.g. send a specific message back to the browser. Exporting them as values is
// the idiomatic Go way to make error conditions part of a package's API.
var (
	ErrOutOfBounds  = errors.New("move is outside the board")
	ErrCellOccupied = errors.New("cell is already occupied")
	ErrGameOver     = errors.New("game is already over")
)

// Game is the complete state of one Gomoku match. It is a mutable struct: Play
// changes it in place. The fields are unexported so the only way to advance the
// game is through methods, which keeps the rules in one place.
type Game struct {
	board  [BoardSize][BoardSize]Stone
	turn   Stone // whose move it is: Black or White
	status Status
}

// New returns a fresh game. Black moves first, as is conventional.
func New() *Game {
	return &Game{turn: Black, status: InProgress}
}

// Turn reports whose move it is.
func (g *Game) Turn() Stone { return g.turn }

// Status reports the lifecycle state (in progress / won / draw).
func (g *Game) Status() Status { return g.status }

// At returns the stone at a cell. It is used by the server to render the board
// and by tests. Out-of-range coordinates return Empty rather than panicking, so
// callers can probe freely.
func (g *Game) At(x, y int) Stone {
	if !inBounds(x, y) {
		return Empty
	}
	return g.board[y][x]
}

// inBounds is a tiny helper so the bounds rule lives in exactly one place.
func inBounds(x, y int) bool {
	return x >= 0 && x < BoardSize && y >= 0 && y < BoardSize
}
