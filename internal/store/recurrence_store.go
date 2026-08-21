package store

import "calendar/internal/model"

func (s *MemoryStore) CreateRecurrence(r *model.Recurrence) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recurrences[r.ID] = r
	return nil
}

func (s *MemoryStore) GetRecurrence(id string) (*model.Recurrence, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.recurrences[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListRecurrences() []*model.Recurrence {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Recurrence, 0, len(s.recurrences))
	for _, r := range s.recurrences {
		list = append(list, r)
	}
	return list
}

func (s *MemoryStore) GetRecurrenceByEvent(eventID string) (*model.Recurrence, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, r := range s.recurrences {
		if r.EventID == eventID {
			return r, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) UpdateRecurrence(r *model.Recurrence) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.recurrences[r.ID]; !ok {
		return ErrNotFound
	}
	s.recurrences[r.ID] = r
	return nil
}

func (s *MemoryStore) DeleteRecurrence(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.recurrences[id]; !ok {
		return ErrNotFound
	}
	delete(s.recurrences, id)
	return nil
}
