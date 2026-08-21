// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"calendar/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

type Store interface {
	CreateUser(u *model.User) error
	GetUser(id string) (*model.User, error)
	GetUserByEmail(email string) (*model.User, error)
	ListUsers() []*model.User
	UpdateUser(u *model.User) error
	DeleteUser(id string) error

	CreateCalendar(c *model.Calendar) error
	GetCalendar(id string) (*model.Calendar, error)
	ListCalendars() []*model.Calendar
	UpdateCalendar(c *model.Calendar) error
	DeleteCalendar(id string) error

	CreateEvent(e *model.Event) error
	GetEvent(id string) (*model.Event, error)
	ListEvents() []*model.Event
	ListEventsByCalendar(calendarID string) []*model.Event
	UpdateEvent(e *model.Event) error
	DeleteEvent(id string) error

	CreateRecurrence(r *model.Recurrence) error
	GetRecurrence(id string) (*model.Recurrence, error)
	ListRecurrences() []*model.Recurrence
	GetRecurrenceByEvent(eventID string) (*model.Recurrence, error)
	UpdateRecurrence(r *model.Recurrence) error
	DeleteRecurrence(id string) error

	CreateReminder(r *model.Reminder) error
	GetReminder(id string) (*model.Reminder, error)
	ListReminders() []*model.Reminder
	UpdateReminder(r *model.Reminder) error
	DeleteReminder(id string) error

	CreateAttendee(a *model.Attendee) error
	GetAttendee(id string) (*model.Attendee, error)
	ListAttendees() []*model.Attendee
	ListAttendeesByEvent(eventID string) []*model.Attendee
	UpdateAttendee(a *model.Attendee) error
	DeleteAttendee(id string) error
}
