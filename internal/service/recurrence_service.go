package service

import (
	"sort"
	"time"

	"calendar/internal/model"
	"calendar/internal/store"
	"calendar/pkg/idgen"
)

func (s *Service) CreateRecurrence(input model.Recurrence) (*model.Recurrence, error) {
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
	r := &model.Recurrence{
		ID:        idgen.Hex(),
		EventID:   input.EventID,
		Frequency: input.Frequency,
		Interval:  input.Interval,
		Until:     input.Until,
		Count:     input.Count,
		CreatedAt: now,
	}
	if err := s.store.CreateRecurrence(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) ListRecurrences(filter model.RecurrenceFilter, page, size int) ([]*model.Recurrence, int, error) {
	all := s.store.ListRecurrences()
	matched := make([]*model.Recurrence, 0, len(all))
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
		return []*model.Recurrence{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetRecurrence(id string) (*model.Recurrence, error) {
	return s.store.GetRecurrence(id)
}

func (s *Service) UpdateRecurrence(id string, input model.Recurrence) (*model.Recurrence, error) {
	r, err := s.store.GetRecurrence(id)
	if err != nil {
		return nil, err
	}
	if input.Frequency != "" {
		r.Frequency = input.Frequency
	}
	if input.Interval > 0 {
		r.Interval = input.Interval
	}
	if !input.Until.IsZero() {
		r.Until = input.Until
	}
	if input.Count >= 0 {
		r.Count = input.Count
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateRecurrence(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) DeleteRecurrence(id string) error {
	return s.store.DeleteRecurrence(id)
}

func (s *Service) GenerateOccurrences(eventID string, max int) ([]time.Time, error) {
	rec, err := s.store.GetRecurrenceByEvent(eventID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("event_id", "该事件没有重复规则")
		}
		return nil, err
	}
	ev, err := s.store.GetEvent(eventID)
	if err != nil {
		return nil, err
	}
	results := make([]time.Time, 0)
	current := ev.StartTime
	count := 0
	limit := rec.Count
	if limit == 0 {
		limit = max
	}
	for count < limit && count < max {
		if !rec.Until.IsZero() && current.After(rec.Until) {
			break
		}
		results = append(results, current)
		count++
		switch rec.Frequency {
		case model.RecurrenceDaily:
			current = current.AddDate(0, 0, rec.Interval)
		case model.RecurrenceWeekly:
			current = current.AddDate(0, 0, 7*rec.Interval)
		case model.RecurrenceMonthly:
			current = current.AddDate(0, rec.Interval, 0)
		}
	}
	return results, nil
}
