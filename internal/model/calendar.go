package model

import (
	"strings"
	"time"
)

type Calendar struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Color       string    `json:"color"`
	OwnerID     string    `json:"owner_id"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (c *Calendar) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	c.Color = strings.TrimSpace(c.Color)
	if c.Name == "" {
		return NewValidationError("name", "日历名称不能为空")
	}
	if c.Color == "" {
		return NewValidationError("color", "颜色不能为空")
	}
	if c.OwnerID == "" {
		return NewValidationError("owner_id", "所有者不能为空")
	}
	return nil
}

type CalendarFilter struct {
	OwnerID string
	Keyword string
}

func (f CalendarFilter) Match(c *Calendar) bool {
	if f.OwnerID != "" && c.OwnerID != f.OwnerID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Name), k) {
			return false
		}
	}
	return true
}
