package model

import (
	"strings"
	"time"
)

const (
	ReminderMethodPopup = "popup"
	ReminderMethodEmail = "email"

	ReminderStatusActive = "active"
	ReminderStatusDone   = "done"
)

type Reminder struct {
	ID             string    `json:"id"`
	EventID        string    `json:"event_id"`
	OffsetMinutes  int       `json:"offset_minutes"`
	Method         string    `json:"method"`
	Status         string    `json:"status"`
	RemindAt       time.Time `json:"remind_at"`
	CreatedAt      time.Time `json:"created_at"`
}

func (r *Reminder) Validate() error {
	r.Method = strings.TrimSpace(r.Method)
	if r.EventID == "" {
		return NewValidationError("event_id", "事件不能为空")
	}
	if r.OffsetMinutes < 0 {
		return NewValidationError("offset_minutes", "提醒偏移不能为负数")
	}
	if r.Method == "" {
		return NewValidationError("method", "提醒方式不能为空")
	}
	if r.Method != ReminderMethodPopup && r.Method != ReminderMethodEmail {
		return NewValidationError("method", "提醒方式不合法")
	}
	if r.Status == "" {
		r.Status = ReminderStatusActive
	}
	if r.Status != ReminderStatusActive && r.Status != ReminderStatusDone {
		return NewValidationError("status", "提醒状态不合法")
	}
	return nil
}

type ReminderFilter struct {
	EventID string
	Status  string
	Method  string
}

func (f ReminderFilter) Match(r *Reminder) bool {
	if f.EventID != "" && r.EventID != f.EventID {
		return false
	}
	if f.Status != "" && r.Status != f.Status {
		return false
	}
	if f.Method != "" && r.Method != f.Method {
		return false
	}
	return true
}
