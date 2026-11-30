package room

import (
	"sync"
	"time"
)

// Persister is the registry's view of durable storage. The store package
// implements it. Defining the interface here (rather than importing store)
// keeps the dependency pointing one way: store imports room, not vice versa.
type Persister interface {
	Save(RoomSnapshot) error
	Delete(code string) error
}

// Registry is the server-wide collection of active rooms, keyed by code. It has
// its own mutex — separate from each Room's mutex — guarding only the map
// itself (adding, finding, removing rooms). A Room's own mutex guards that
// room's game state. Keeping the two locks separate means creating or listing
// rooms never blocks on a move being played in some unrelated game.
//
// The optional store persists rooms write-through. If it is nil, the registry
// is purely in-memory (used by tests and the local phase).
type Registry struct {
	mu    sync.Mutex
	rooms map[string]*Room
	store Persister
	log   persistLogger
}

// persistLogger is the minimal logging the registry needs; *slog.Logger
// satisfies it. Kept tiny so room has no logging dependency.
type persistLogger interface {
	Warn(msg string, args ...any)
}

// NewRegistry returns an empty in-memory registry (no persistence).
func NewRegistry() *Registry {
	return &Registry{rooms: make(map[string]*Room)}
}

// NewRegistryWithStore returns a registry backed by a persister, rehydrated
// with every room the store already holds. A room whose snapshot cannot be
// rebuilt is skipped and logged rather than aborting startup.
func NewRegistryWithStore(store Persister, log persistLogger, snaps []RoomSnapshot) *Registry {
	reg := &Registry{rooms: make(map[string]*Room), store: store, log: log}
	for _, snap := range snaps {
		r, err := roomFromSnapshot(snap)
		if err != nil {
			if log != nil {
				log.Warn("skipping corrupt room on load", "code", snap.Code, "err", err)
			}
			continue
		}
		reg.rooms[r.Code] = r
	}
	return reg
}

// persist writes a room through to the store, if one is configured. Errors are
// logged, not returned: a persistence failure must not break live play (the
// in-memory copy is the authority). Callers invoke this after a state change.
func (reg *Registry) persist(r *Room) {
	if reg.store == nil {
		return
	}
	if err := reg.store.Save(r.Snapshot()); err != nil && reg.log != nil {
		reg.log.Warn("failed to persist room", "code", r.Code, "err", err)
	}
}

// Persist is the exported hook the server calls after a move/join/reset to
// write the room through to storage.
func (reg *Registry) Persist(r *Room) { reg.persist(r) }

// Create makes a new room with a unique code and returns it. It retries on the
// rare chance of a code collision with an existing room.
func (reg *Registry) Create() *Room {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	for {
		code := newCode()
		if _, exists := reg.rooms[code]; exists {
			continue // collision, try another code
		}
		r := newRoom(code)
		reg.rooms[code] = r
		reg.persist(r)
		return r
	}
}

// Get returns the room with the given code, or (nil, false) if none exists.
func (reg *Registry) Get(code string) (*Room, bool) {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	r, ok := reg.rooms[code]
	return r, ok
}

// Remove deletes a room from the registry and from storage (e.g. when it
// becomes empty). It is safe to call for a code that is not present.
func (reg *Registry) Remove(code string) {
	reg.mu.Lock()
	delete(reg.rooms, code)
	store := reg.store
	reg.mu.Unlock()

	if store != nil {
		if err := store.Delete(code); err != nil && reg.log != nil {
			reg.log.Warn("failed to delete room from store", "code", code, "err", err)
		}
	}
}

// SweepIdle removes every room that has had no connections and no activity
// since cutoff, deleting it from storage too. It returns the codes removed, for
// logging. The janitor goroutine calls this periodically so abandoned rooms do
// not accumulate forever.
func (reg *Registry) SweepIdle(cutoff time.Time) []string {
	reg.mu.Lock()
	var idle []*Room
	for _, r := range reg.rooms {
		if r.idleSince(cutoff) {
			idle = append(idle, r)
		}
	}
	for _, r := range idle {
		delete(reg.rooms, r.Code)
	}
	store := reg.store
	reg.mu.Unlock()

	codes := make([]string, 0, len(idle))
	for _, r := range idle {
		codes = append(codes, r.Code)
		if store != nil {
			if err := store.Delete(r.Code); err != nil && reg.log != nil {
				reg.log.Warn("failed to delete idle room from store", "code", r.Code, "err", err)
			}
		}
	}
	return codes
}

// List returns a snapshot view of every room, for the lobby page. It copies the
// data out under lock so the caller can serialize it without holding any lock.
func (reg *Registry) List() []RoomView {
	reg.mu.Lock()
	// Collect the room pointers first, then release the registry lock before
	// locking each room, to avoid holding two locks at once.
	rooms := make([]*Room, 0, len(reg.rooms))
	for _, r := range reg.rooms {
		rooms = append(rooms, r)
	}
	reg.mu.Unlock()

	views := make([]RoomView, 0, len(rooms))
	for _, r := range rooms {
		views = append(views, r.View())
	}
	return views
}
