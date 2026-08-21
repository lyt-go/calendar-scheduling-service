package model

import (
	"strings"
	"time"
)

const (
	UserStatusActive   = "active"
	UserStatusDisabled = "disabled"
)

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (u *User) Validate() error {
	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.TrimSpace(u.Email)
	if u.Name == "" {
		return NewValidationError("name", "用户名称不能为空")
	}
	if u.Email == "" {
		return NewValidationError("email", "邮箱不能为空")
	}
	if u.Status == "" {
		u.Status = UserStatusActive
	}
	if u.Status != UserStatusActive && u.Status != UserStatusDisabled {
		return NewValidationError("status", "用户状态不合法")
	}
	return nil
}

type UserFilter struct {
	Status  string
	Keyword string
}

func (f UserFilter) Match(u *User) bool {
	if f.Status != "" && u.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(u.Name), k) &&
			!strings.Contains(strings.ToLower(u.Email), k) {
			return false
		}
	}
	return true
}
