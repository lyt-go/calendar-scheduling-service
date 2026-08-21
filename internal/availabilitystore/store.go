package availabilitystore

import (
	"sync"

	"calendar/internal/availabilitymodel"
)

type Store struct {
	mu   sync.RWMutex
	view *availabilitymodel.View
}

// New takes ownership of a defensive copy of the supplied view so the
// caller can keep mutating its own pointer without leaking into the store.
func New(view *availabilitymodel.View) *Store {
	return &Store{view: availabilitymodel.Clone(view)}
}

// Get returns a defensive copy of the stored view. Callers may mutate the
// returned pointer freely without corrupting the store's internal state.
func (s *Store) Get() *availabilitymodel.View {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return availabilitymodel.Clone(s.view)
}

// Update replaces the stored view with a defensive copy of the supplied
// view, so subsequent caller mutations never leak into the store.
func (s *Store) Update(view *availabilitymodel.View) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.view = availabilitymodel.Clone(view)
}
