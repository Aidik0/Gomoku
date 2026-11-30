package store

import (
	"path/filepath"
	"testing"

	"github.com/Aidik0/gomoku/internal/game"
	"github.com/Aidik0/gomoku/internal/room"
)

// TestSaveLoadRoundTrip saves a room snapshot, reopens the database, and checks
// the snapshot comes back intact — the core guarantee of persistence.
func TestSaveLoadRoundTrip(t *testing.T) {
	// t.TempDir is removed automatically after the test.
	path := filepath.Join(t.TempDir(), "test.db")

	st, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	// Build a snapshot with a couple of stones and both seats filled.
	var snap room.RoomSnapshot
	snap.Code = "AB12"
	snap.BlackToken = "alice"
	snap.WhiteToken = "bob"
	snap.Game.Turn = game.White
	snap.Game.Status = game.InProgress
	snap.Game.Board[7][7] = game.Black
	snap.Game.Board[8][8] = game.White

	if err := st.Save(snap); err != nil {
		t.Fatalf("save: %v", err)
	}
	// Saving again with the same code must upsert, not duplicate.
	if err := st.Save(snap); err != nil {
		t.Fatalf("second save: %v", err)
	}
	st.Close()

	// Reopen and load.
	st2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer st2.Close()

	got, err := st2.LoadAll()
	if err != nil {
		t.Fatalf("loadall: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("loaded %d rooms; want 1 (upsert, not duplicate)", len(got))
	}
	g := got[0]
	if g.Code != "AB12" || g.BlackToken != "alice" || g.WhiteToken != "bob" {
		t.Fatalf("room metadata wrong: %+v", g)
	}
	if g.Game.Turn != game.White || g.Game.Board[7][7] != game.Black || g.Game.Board[8][8] != game.White {
		t.Fatalf("game state not preserved: %+v", g.Game)
	}
}

// TestDelete removes a room and confirms it is gone.
func TestDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer st.Close()

	snap := room.RoomSnapshot{Code: "ZZ99"}
	snap.Game.Turn = game.Black
	if err := st.Save(snap); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := st.Delete("ZZ99"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	got, _ := st.LoadAll()
	if len(got) != 0 {
		t.Fatalf("after delete loaded %d; want 0", len(got))
	}
}
