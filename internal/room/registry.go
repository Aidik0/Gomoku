package room

import "sync"

// Registry is the server-wide collection of active rooms, keyed by code. It has
// its own mutex — separate from each Room's mutex — guarding only the map
// itself (adding, finding, removing rooms). A Room's own mutex guards that
// room's game state. Keeping the two locks separate means creating or listing
// rooms never blocks on a move being played in some unrelated game.
type Registry struct {
	mu    sync.Mutex
	rooms map[string]*Room
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{rooms: make(map[string]*Room)}
}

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

// Remove deletes a room from the registry (e.g. when it becomes empty). It is
// safe to call for a code that is not present.
func (reg *Registry) Remove(code string) {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	delete(reg.rooms, code)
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
