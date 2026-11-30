package room

import (
	"testing"
	"time"
)

// memStore is an in-memory Persister for testing the registry's persistence
// wiring without a real database.
type memStore struct {
	saved   map[string]RoomSnapshot
	deleted map[string]bool
}

func newMemStore() *memStore {
	return &memStore{saved: map[string]RoomSnapshot{}, deleted: map[string]bool{}}
}
func (m *memStore) Save(s RoomSnapshot) error { m.saved[s.Code] = s; return nil }
func (m *memStore) Delete(code string) error  { delete(m.saved, code); m.deleted[code] = true; return nil }

// snapshots returns the stored snapshots as a slice, as LoadAll would.
func (m *memStore) snapshots() []RoomSnapshot {
	out := make([]RoomSnapshot, 0, len(m.saved))
	for _, s := range m.saved {
		out = append(out, s)
	}
	return out
}

// TestPersistAndReload simulates a restart: play a game in one registry, then
// build a fresh registry from the store and confirm seats and board survived,
// and that the same token reconnects to the same seat.
func TestPersistAndReload(t *testing.T) {
	store := newMemStore()
	reg := NewRegistryWithStore(store, nil, nil)

	rm := reg.Create()           // persisted on create
	rm.Join("alice")             // black
	rm.Join("bob")               // white
	reg.Persist(rm)              // server persists after join
	if err := rm.Play("alice", 7, 7); err != nil {
		t.Fatalf("play: %v", err)
	}
	reg.Persist(rm) // server persists after move

	// "Restart": new registry loaded from the same store.
	reg2 := NewRegistryWithStore(store, nil, store.snapshots())
	rm2, ok := reg2.Get(rm.Code)
	if !ok {
		t.Fatalf("room %s not reloaded", rm.Code)
	}

	// The board and turn survived.
	st := rm2.StateFor("alice")
	if st.Board[7][7] != "black" {
		t.Fatalf("stone lost on reload: %q", st.Board[7][7])
	}
	if st.Turn != "white" {
		t.Fatalf("turn lost on reload: %q", st.Turn)
	}
	// alice's token still maps to black (reconnection works).
	if st.YourSeat != "black" {
		t.Fatalf("alice seat after reload = %q; want black", st.YourSeat)
	}
	// A stranger still cannot take a seat (both are held by tokens).
	if _, err := rm2.Join("carol"); err == nil {
		t.Fatalf("stranger joined a full reloaded room")
	}
}

// TestSweepIdleRemovesAbandoned checks the janitor removes a room with no
// connections past the cutoff, and deletes it from the store.
func TestSweepIdleRemovesAbandoned(t *testing.T) {
	store := newMemStore()
	reg := NewRegistryWithStore(store, nil, nil)
	rm := reg.Create()

	// Nothing connected; sweep with a cutoff in the future removes it.
	removed := reg.SweepIdle(time.Now().Add(time.Hour))
	if len(removed) != 1 || removed[0] != rm.Code {
		t.Fatalf("swept %v; want [%s]", removed, rm.Code)
	}
	if !store.deleted[rm.Code] {
		t.Fatalf("room not deleted from store")
	}
	if _, ok := reg.Get(rm.Code); ok {
		t.Fatalf("room still present after sweep")
	}
}
