package service

import (
	"sort"
	"time"

	"calendar/internal/model"
	"calendar/internal/store"
	"calendar/pkg/idgen"
)

func (s *Service) CreateCalendar(input model.Calendar) (*model.Calendar, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetUser(input.OwnerID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("owner_id", "所有者不存在")
		}
		return nil, err
	}
	now := time.Now()
	c := &model.Calendar{
		ID:          idgen.Hex(),
		Name:        input.Name,
		Color:       input.Color,
		OwnerID:     input.OwnerID,
		Description: input.Description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateCalendar(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) ListCalendars(filter model.CalendarFilter, page, size int) ([]*model.Calendar, int, error) {
	all := s.store.ListCalendars()
	matched := make([]*model.Calendar, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Calendar{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetCalendar(id string) (*model.Calendar, error) {
	return s.store.GetCalendar(id)
}

func (s *Service) UpdateCalendar(id string, input model.Calendar) (*model.Calendar, error) {
	c, err := s.store.GetCalendar(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		c.Name = input.Name
	}
	if input.Color != "" {
		c.Color = input.Color
	}
	if input.Description != "" {
		c.Description = input.Description
	}
	if input.OwnerID != "" {
		if _, err := s.store.GetUser(input.OwnerID); err != nil {
			if err == store.ErrNotFound {
				return nil, model.NewValidationError("owner_id", "所有者不存在")
			}
			return nil, err
		}
		c.OwnerID = input.OwnerID
	}
	c.UpdatedAt = time.Now()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateCalendar(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteCalendar(id string) error {
	return s.store.DeleteCalendar(id)
}
