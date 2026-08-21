package availabilityservice

import (
	"calendar/internal/availabilitycache"
	"calendar/internal/availabilitymodel"
	"calendar/internal/availabilitystore"
)

type Service struct {
	store *availabilitystore.Store
	cache *availabilitycache.Cache
	last  *availabilitymodel.View
}

func New(store *availabilitystore.Store, cache *availabilitycache.Cache) *Service {
	return &Service{store: store, cache: cache}
}

// Load publishes the current store view as a frozen snapshot: the cache holds
// its own copy and the returned pointer is a separate copy, so a background
// refresh that updates the store can never mutate what callers already hold.
func (s *Service) Load() *availabilitymodel.View {
	s.last = s.store.Get()
	s.cache.Put(s.last)
	return availabilitymodel.Clone(s.last)
}

// Last returns a defensive copy of the most recently loaded snapshot, so
// callers can mutate the returned pointer without corrupting the service's
// internal state.
func (s *Service) Last() *availabilitymodel.View {
	return availabilitymodel.Clone(s.last)
}
