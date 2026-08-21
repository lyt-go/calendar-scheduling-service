package store

import "calendar/internal/model"

func (s *MemoryStore) CreateAttendee(a *model.Attendee) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.attendees {
		if exist.EventID == a.EventID && exist.UserID == a.UserID {
			return ErrConflict
		}
	}
	s.attendees[a.ID] = a
	return nil
}

func (s *MemoryStore) GetAttendee(id string) (*model.Attendee, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.attendees[id]
	if !ok {
		return nil, ErrNotFound
	}
	return a, nil
}

func (s *MemoryStore) ListAttendees() []*model.Attendee {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Attendee, 0, len(s.attendees))
	for _, a := range s.attendees {
		list = append(list, a)
	}
	return list
}

func (s *MemoryStore) ListAttendeesByEvent(eventID string) []*model.Attendee {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Attendee, 0)
	for _, a := range s.attendees {
		if a.EventID == eventID {
			list = append(list, a)
		}
	}
	return list
}

func (s *MemoryStore) UpdateAttendee(a *model.Attendee) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.attendees[a.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.attendees {
		if exist.ID != a.ID && exist.EventID == a.EventID && exist.UserID == a.UserID {
			return ErrConflict
		}
	}
	s.attendees[a.ID] = a
	return nil
}

func (s *MemoryStore) DeleteAttendee(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.attendees[id]; !ok {
		return ErrNotFound
	}
	delete(s.attendees, id)
	return nil
}
