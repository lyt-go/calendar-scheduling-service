package availabilitystore

import (
	"sync"

	"calendar/internal/availabilitymodel"
)

type Store struct {
	mu   sync.RWMutex
	view *availabilitymodel.View
}

func New(view *availabilitymodel.View) *Store { return &Store{view: view} }

func (s *Store) Get() *availabilitymodel.View {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.view
}

func (s *Store) Update(view *availabilitymodel.View) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.view = view
}
