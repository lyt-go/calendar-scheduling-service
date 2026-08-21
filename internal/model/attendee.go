package model

import (
	"time"
)

const (
	AttendeeStatusPending  = "pending"
	AttendeeStatusAccepted = "accepted"
	AttendeeStatusDeclined = "declined"
)

var attendeeTransitions = map[string]map[string]bool{
	AttendeeStatusPending:  {AttendeeStatusAccepted: true, AttendeeStatusDeclined: true},
	AttendeeStatusAccepted: {},
	AttendeeStatusDeclined: {},
}

func AttendeeCanTransition(from, to string) bool {
	if m, ok := attendeeTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Attendee struct {
	ID          string    `json:"id"`
	EventID     string    `json:"event_id"`
	UserID      string    `json:"user_id"`
	Status      string    `json:"status"`
	RespondedAt time.Time `json:"responded_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

func (a *Attendee) Validate() error {
	if a.EventID == "" {
		return NewValidationError("event_id", "事件不能为空")
	}
	if a.UserID == "" {
		return NewValidationError("user_id", "用户不能为空")
	}
	if a.Status == "" {
		a.Status = AttendeeStatusPending
	}
	if a.Status != AttendeeStatusPending && a.Status != AttendeeStatusAccepted && a.Status != AttendeeStatusDeclined {
		return NewValidationError("status", "参与者状态不合法")
	}
	return nil
}

type AttendeeFilter struct {
	EventID string
	UserID  string
	Status  string
}

func (f AttendeeFilter) Match(a *Attendee) bool {
	if f.EventID != "" && a.EventID != f.EventID {
		return false
	}
	if f.UserID != "" && a.UserID != f.UserID {
		return false
	}
	if f.Status != "" && a.Status != f.Status {
		return false
	}
	return true
}
