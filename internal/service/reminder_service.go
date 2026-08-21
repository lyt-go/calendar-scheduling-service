package service

import (
	"sort"
	"time"

	"calendar/internal/model"
	"calendar/internal/store"
	"calendar/pkg/idgen"
)

func (s *Service) CreateReminder(input model.Reminder) (*model.Reminder, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetEvent(input.EventID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("event_id", "事件不存在")
		}
		return nil, err
	}
	now := time.Now()
	r := &model.Reminder{
		ID:            idgen.Hex(),
		EventID:       input.EventID,
		OffsetMinutes: input.OffsetMinutes,
		Method:        input.Method,
		Status:        input.Status,
		CreatedAt:     now,
	}
	ev, err := s.store.GetEvent(input.EventID)
	if err == nil {
		r.RemindAt = ev.StartTime.Add(-time.Duration(input.OffsetMinutes) * time.Minute)
	}
	if err := s.store.CreateReminder(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) ListReminders(filter model.ReminderFilter, page, size int) ([]*model.Reminder, int, error) {
	all := s.store.ListReminders()
	matched := make([]*model.Reminder, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Reminder{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetReminder(id string) (*model.Reminder, error) {
	return s.store.GetReminder(id)
}

func (s *Service) UpdateReminder(id string, input model.Reminder) (*model.Reminder, error) {
	r, err := s.store.GetReminder(id)
	if err != nil {
		return nil, err
	}
	if input.Method != "" {
		r.Method = input.Method
	}
	if input.Status != "" {
		r.Status = input.Status
	}
	if input.OffsetMinutes >= 0 {
		r.OffsetMinutes = input.OffsetMinutes
		ev, err := s.store.GetEvent(r.EventID)
		if err == nil {
			r.RemindAt = ev.StartTime.Add(-time.Duration(input.OffsetMinutes) * time.Minute)
		}
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateReminder(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) DeleteReminder(id string) error {
	return s.store.DeleteReminder(id)
}
