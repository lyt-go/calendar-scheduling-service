package store

import "calendar/internal/model"

func (s *MemoryStore) CreateCalendar(c *model.Calendar) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calendars[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCalendar(id string) (*model.Calendar, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.calendars[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListCalendars() []*model.Calendar {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Calendar, 0, len(s.calendars))
	for _, c := range s.calendars {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) UpdateCalendar(c *model.Calendar) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.calendars[c.ID]; !ok {
		return ErrNotFound
	}
	s.calendars[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteCalendar(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.calendars[id]; !ok {
		return ErrNotFound
	}
	delete(s.calendars, id)
	return nil
}
