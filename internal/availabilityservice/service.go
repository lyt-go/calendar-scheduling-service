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

func (s *Service) Load() *availabilitymodel.View {
	s.last = s.store.Get()
	s.cache.Put(s.last)
	return s.last
}

func (s *Service) Last() *availabilitymodel.View { return s.last }
