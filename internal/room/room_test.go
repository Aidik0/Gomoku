package room

import (
	"errors"
	"testing"
)

// TestJoinAssignsSeatsInOrder checks black is given out first, then white, and
// a third distinct player is rejected.
func TestJoinAssignsSeatsInOrder(t *testing.T) {
	r := newRoom("TEST")

	s1, err := r.Join("alice")
	if err != nil || s1 != SeatBlack {
		t.Fatalf("first join = %v, %v; want black, nil", s1, err)
	}
	s2, err := r.Join("bob")
	if err != nil || s2 != SeatWhite {
		t.Fatalf("second join = %v, %v; want white, nil", s2, err)
	}
	if _, err := r.Join("carol"); !errors.Is(err, ErrRoomFull) {
		t.Fatalf("third join err = %v; want ErrRoomFull", err)
	}
}

// TestJoinIsIdempotent checks that the same player rejoining keeps their seat
// and does not consume the second seat.
func TestJoinIsIdempotent(t *testing.T) {
	r := newRoom("TEST")
	s1, _ := r.Join("alice")
	s1again, err := r.Join("alice")
	if err != nil || s1again != s1 {
		t.Fatalf("rejoin = %v, %v; want %v, nil", s1again, err, s1)
	}
	// Bob should still be able to take white.
	if s2, err := r.Join("bob"); err != nil || s2 != SeatWhite {
		t.Fatalf("bob join = %v, %v; want white, nil", s2, err)
	}
}

// TestPlayEnforcesTurnOrder checks seat/turn rules layered on the engine.
func TestPlayEnforcesTurnOrder(t *testing.T) {
	r := newRoom("TEST")
	r.Join("alice") // black
	r.Join("bob")   // white

	// A player with no seat cannot move.
	if err := r.Play("stranger", 0, 0); !errors.Is(err, ErrNotPlaying) {
		t.Fatalf("stranger play err = %v; want ErrNotPlaying", err)
	}
	// White cannot move first.
	if err := r.Play("bob", 0, 0); !errors.Is(err, ErrNotYourTurn) {
		t.Fatalf("white-first err = %v; want ErrNotYourTurn", err)
	}
	// Black moves, then white, fine.
	if err := r.Play("alice", 0, 0); err != nil {
		t.Fatalf("black move: %v", err)
	}
	if err := r.Play("bob", 1, 0); err != nil {
		t.Fatalf("white move: %v", err)
	}
	// Black again out of turn is fine only when it is black's turn — now it is.
	if err := r.Play("alice", 2, 0); err != nil {
		t.Fatalf("black second move: %v", err)
	}
}

// TestViewStatus checks the lobby summary reflects seat occupancy.
func TestViewStatus(t *testing.T) {
	r := newRoom("TEST")
	if v := r.View(); v.Players != 0 || v.Status != "waiting" {
		t.Fatalf("empty view = %+v; want 0 waiting", v)
	}
	r.Join("alice")
	if v := r.View(); v.Players != 1 || v.Status != "waiting" {
		t.Fatalf("one-player view = %+v; want 1 waiting", v)
	}
	r.Join("bob")
	if v := r.View(); v.Players != 2 || v.Status != "in progress" {
		t.Fatalf("two-player view = %+v; want 2 in progress", v)
	}
}

// TestRegistryCreateGetRemove checks the registry lifecycle and code uniqueness.
func TestRegistryCreateGetRemove(t *testing.T) {
	reg := NewRegistry()
	r1 := reg.Create()
	r2 := reg.Create()
	if r1.Code == r2.Code {
		t.Fatalf("two rooms share code %q", r1.Code)
	}
	if got, ok := reg.Get(r1.Code); !ok || got != r1 {
		t.Fatalf("Get(%q) = %v, %v; want the room", r1.Code, got, ok)
	}
	reg.Remove(r1.Code)
	if _, ok := reg.Get(r1.Code); ok {
		t.Fatalf("room still present after Remove")
	}
	if got := reg.List(); len(got) != 1 {
		t.Fatalf("List len = %d; want 1", len(got))
	}
}
