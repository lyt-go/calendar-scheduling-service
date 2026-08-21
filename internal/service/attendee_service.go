package service

import (
	"sort"
	"time"

	"calendar/internal/model"
	"calendar/internal/store"
	"calendar/pkg/idgen"
)

func (s *Service) CreateAttendee(input model.Attendee) (*model.Attendee, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetEvent(input.EventID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("event_id", "事件不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetUser(input.UserID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("user_id", "用户不存在")
		}
		return nil, err
	}
	now := time.Now()
	a := &model.Attendee{
		ID:        idgen.Hex(),
		EventID:   input.EventID,
		UserID:    input.UserID,
		Status:    input.Status,
		CreatedAt: now,
	}
	if err := s.store.CreateAttendee(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) ListAttendees(filter model.AttendeeFilter, page, size int) ([]*model.Attendee, int, error) {
	all := s.store.ListAttendees()
	matched := make([]*model.Attendee, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Attendee{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) GetAttendee(id string) (*model.Attendee, error) {
	return s.store.GetAttendee(id)
}

func (s *Service) UpdateAttendee(id string, input model.Attendee) (*model.Attendee, error) {
	a, err := s.store.GetAttendee(id)
	if err != nil {
		return nil, err
	}
	if input.Status != "" && input.Status != a.Status {
		if !model.AttendeeCanTransition(a.Status, input.Status) {
			return nil, model.NewValidationError("status", "状态转换不合法")
		}
		a.Status = input.Status
		a.RespondedAt = time.Now()
	}
	if err := a.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateAttendee(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) DeleteAttendee(id string) error {
	return s.store.DeleteAttendee(id)
}

func (s *Service) AcceptAttendee(id string) (*model.Attendee, error) {
	a, err := s.store.GetAttendee(id)
	if err != nil {
		return nil, err
	}
	if !model.AttendeeCanTransition(a.Status, model.AttendeeStatusAccepted) {
		return nil, model.NewValidationError("status", "无法接受邀请")
	}
	a.Status = model.AttendeeStatusAccepted
	a.RespondedAt = time.Now()
	if err := s.store.UpdateAttendee(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) DeclineAttendee(id string) (*model.Attendee, error) {
	a, err := s.store.GetAttendee(id)
	if err != nil {
		return nil, err
	}
	if !model.AttendeeCanTransition(a.Status, model.AttendeeStatusDeclined) {
		return nil, model.NewValidationError("status", "无法拒绝邀请")
	}
	a.Status = model.AttendeeStatusDeclined
	a.RespondedAt = time.Now()
	if err := s.store.UpdateAttendee(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) BatchRespondAttendees(eventID string, userIDs []string, status string) (int, error) {
	if status != model.AttendeeStatusAccepted && status != model.AttendeeStatusDeclined {
		return 0, model.NewValidationError("status", "批量应答状态不合法")
	}
	all := s.store.ListAttendeesByEvent(eventID)
	count := 0
	for _, a := range all {
		for _, uid := range userIDs {
			if a.UserID == uid && model.AttendeeCanTransition(a.Status, status) {
				a.Status = status
				a.RespondedAt = time.Now()
				_ = s.store.UpdateAttendee(a)
				count++
			}
		}
	}
	return count, nil
}
