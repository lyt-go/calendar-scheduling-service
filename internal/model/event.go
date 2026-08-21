package model

import (
	"strings"
	"time"
)

const (
	EventStatusPending    = "pending"
	EventStatusConfirmed  = "confirmed"
	EventStatusCancelled  = "cancelled"
)

var eventTransitions = map[string]map[string]bool{
	EventStatusPending:   {EventStatusConfirmed: true, EventStatusCancelled: true},
	EventStatusConfirmed: {},
	EventStatusCancelled: {},
}

func EventCanTransition(from, to string) bool {
	if m, ok := eventTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Event struct {
	ID          string    `json:"id"`
	CalendarID  string    `json:"calendar_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	AllDay      bool      `json:"all_day"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (e *Event) Validate() error {
	e.Title = strings.TrimSpace(e.Title)
	if e.Title == "" {
		return NewValidationError("title", "事件标题不能为空")
	}
	if e.CalendarID == "" {
		return NewValidationError("calendar_id", "日历不能为空")
	}
	if e.Status == "" {
		e.Status = EventStatusPending
	}
	if e.Status != EventStatusPending && e.Status != EventStatusConfirmed && e.Status != EventStatusCancelled {
		return NewValidationError("status", "事件状态不合法")
	}
	if !e.AllDay && !e.EndTime.After(e.StartTime) {
		return NewValidationError("end_time", "结束时间必须晚于开始时间")
	}
	return nil
}

func (e *Event) Overlaps(other *Event) bool {
	if e.Status == EventStatusCancelled || other.Status == EventStatusCancelled {
		return false
	}
	return e.StartTime.Before(other.EndTime) && e.EndTime.After(other.StartTime)
}

type EventFilter struct {
	CalendarID string
	Status     string
	Keyword    string
	From       time.Time
	To         time.Time
}

func (f EventFilter) Match(e *Event) bool {
	if f.CalendarID != "" && e.CalendarID != f.CalendarID {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	if !f.From.IsZero() && e.EndTime.Before(f.From) {
		return false
	}
	if !f.To.IsZero() && e.StartTime.After(f.To) {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(e.Title), k) &&
			!strings.Contains(strings.ToLower(e.Description), k) {
			return false
		}
	}
	return true
}
