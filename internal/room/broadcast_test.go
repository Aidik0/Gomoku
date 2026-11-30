package room

import "testing"

// fakeConn is a test double for a client connection. It records the last state
// it was sent, standing in for a real WebSocket.
type fakeConn struct {
	token string
	last  GameState
	count int
}

func (f *fakeConn) Send(s GameState) { f.last = s; f.count++ }
func (f *fakeConn) Token() string    { return f.token }

// TestBroadcastReachesBothPlayersWithOwnSeat checks that after a move, both
// connected players receive the updated state, each told their own seat.
func TestBroadcastReachesBothPlayersWithOwnSeat(t *testing.T) {
	r := newRoom("TEST")
	r.Join("alice") // black
	r.Join("bob")   // white

	ca := &fakeConn{token: "alice"}
	cb := &fakeConn{token: "bob"}
	r.AddConn(ca) // register only; no send yet
	r.AddConn(cb)
	r.Broadcast() // one message to each, with its own seat

	if ca.last.YourSeat != "black" {
		t.Fatalf("alice seat = %q; want black", ca.last.YourSeat)
	}
	if cb.last.YourSeat != "white" {
		t.Fatalf("bob seat = %q; want white", cb.last.YourSeat)
	}

	// Black plays, then broadcast. Both see the stone and the turn flip.
	if err := r.Play("alice", 7, 7); err != nil {
		t.Fatalf("play: %v", err)
	}
	r.Broadcast()

	if ca.last.Board[7][7] != "black" || cb.last.Board[7][7] != "black" {
		t.Fatalf("stone not visible to both: alice=%q bob=%q",
			ca.last.Board[7][7], cb.last.Board[7][7])
	}
	if ca.last.Turn != "white" {
		t.Fatalf("turn = %q; want white", ca.last.Turn)
	}
}

// TestRemoveConnKeepsSeat confirms dropping a connection does not free the seat
// (so the player can reconnect).
func TestRemoveConnKeepsSeat(t *testing.T) {
	r := newRoom("TEST")
	r.Join("alice")
	ca := &fakeConn{token: "alice"}
	r.AddConn(ca)

	if remaining := r.RemoveConn(ca); remaining != 0 {
		t.Fatalf("remaining = %d; want 0", remaining)
	}
	// Seat is still alice's: rejoining returns the same seat, and a new player
	// still only gets white.
	if s, _ := r.Join("alice"); s != SeatBlack {
		t.Fatalf("alice seat after disconnect = %v; want black", s)
	}
}
