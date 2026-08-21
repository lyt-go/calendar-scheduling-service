package service

import (
	"sort"
	"time"

	"calendar/internal/model"
	"calendar/internal/store"
	"calendar/pkg/idgen"
)

func (s *Service) CreateEvent(input model.Event) (*model.Event, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCalendar(input.CalendarID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("calendar_id", "日历不存在")
		}
		return nil, err
	}
	existing := s.store.ListEventsByCalendar(input.CalendarID)
	for _, e := range existing {
		if e.ID != input.ID && input.Overlaps(e) {
			return nil, model.NewValidationError("time", "与已有事件时间段冲突")
		}
	}
	now := time.Now()
	e := &model.Event{
		ID:          idgen.Hex(),
		CalendarID:  input.CalendarID,
		Title:       input.Title,
		Description: input.Description,
		Location:    input.Location,
		StartTime:   input.StartTime,
		EndTime:     input.EndTime,
		AllDay:      input.AllDay,
		Status:      input.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateEvent(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) ListEvents(filter model.EventFilter, page, size int) ([]*model.Event, int, error) {
	all := s.store.ListEvents()
	matched := make([]*model.Event, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].StartTime.Before(matched[j].StartTime)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Event{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetEvent(id string) (*model.Event, error) {
	return s.store.GetEvent(id)
}

func (s *Service) UpdateEvent(id string, input model.Event) (*model.Event, error) {
	e, err := s.store.GetEvent(id)
	if err != nil {
		return nil, err
	}
	if input.Title != "" {
		e.Title = input.Title
	}
	if input.Description != "" {
		e.Description = input.Description
	}
	if input.Location != "" {
		e.Location = input.Location
	}
	if !input.StartTime.IsZero() {
		e.StartTime = input.StartTime
	}
	if !input.EndTime.IsZero() {
		e.EndTime = input.EndTime
	}
	if input.CalendarID != "" && input.CalendarID != e.CalendarID {
		if _, err := s.store.GetCalendar(input.CalendarID); err != nil {
			if err == store.ErrNotFound {
				return nil, model.NewValidationError("calendar_id", "日历不存在")
			}
			return nil, err
		}
		e.CalendarID = input.CalendarID
	}
	e.AllDay = input.AllDay
	e.UpdatedAt = time.Now()
	if err := e.Validate(); err != nil {
		return nil, err
	}
	existing := s.store.ListEventsByCalendar(e.CalendarID)
	for _, ex := range existing {
		if ex.ID != e.ID && e.Overlaps(ex) {
			return nil, model.NewValidationError("time", "与已有事件时间段冲突")
		}
	}
	if err := s.store.UpdateEvent(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) DeleteEvent(id string) error {
	return s.store.DeleteEvent(id)
}

func (s *Service) TransitionEventStatus(id string, to string) (*model.Event, error) {
	e, err := s.store.GetEvent(id)
	if err != nil {
		return nil, err
	}
	if !model.EventCanTransition(e.Status, to) {
		return nil, model.NewValidationError("status", "状态转换不合法")
	}
	e.Status = to
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateEvent(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) BatchCancelEventsByDate(calendarID string, date time.Time) (int, error) {
	all := s.store.ListEventsByCalendar(calendarID)
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)
	count := 0
	for _, e := range all {
		if e.StartTime.Before(endOfDay) && e.EndTime.After(startOfDay) {
			if model.EventCanTransition(e.Status, model.EventStatusCancelled) {
				e.Status = model.EventStatusCancelled
				e.UpdatedAt = time.Now()
				_ = s.store.UpdateEvent(e)
				count++
			}
		}
	}
	return count, nil
}
