package model

import (
	"strings"
	"time"
)

const (
	RecurrenceDaily   = "daily"
	RecurrenceWeekly  = "weekly"
	RecurrenceMonthly = "monthly"
)

type Recurrence struct {
	ID         string    `json:"id"`
	EventID    string    `json:"event_id"`
	Frequency  string    `json:"frequency"`
	Interval   int       `json:"interval"`
	Until      time.Time `json:"until,omitempty"`
	Count      int       `json:"count"`
	CreatedAt  time.Time `json:"created_at"`
}

func (r *Recurrence) Validate() error {
	r.Frequency = strings.TrimSpace(r.Frequency)
	if r.EventID == "" {
		return NewValidationError("event_id", "事件不能为空")
	}
	if r.Frequency == "" {
		return NewValidationError("frequency", "重复频率不能为空")
	}
	if r.Frequency != RecurrenceDaily && r.Frequency != RecurrenceWeekly && r.Frequency != RecurrenceMonthly {
		return NewValidationError("frequency", "重复频率不合法")
	}
	if r.Interval <= 0 {
		return NewValidationError("interval", "间隔必须大于0")
	}
	return nil
}

type RecurrenceFilter struct {
	EventID   string
	Frequency string
}

func (f RecurrenceFilter) Match(r *Recurrence) bool {
	if f.EventID != "" && r.EventID != f.EventID {
		return false
	}
	if f.Frequency != "" && r.Frequency != f.Frequency {
		return false
	}
	return true
}
