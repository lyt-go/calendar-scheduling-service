package store

import (
	"sync"

	"calendar/internal/model"
)

type MemoryStore struct {
	mu           sync.RWMutex
	users        map[string]*model.User
	calendars    map[string]*model.Calendar
	events       map[string]*model.Event
	recurrences  map[string]*model.Recurrence
	reminders    map[string]*model.Reminder
	attendees    map[string]*model.Attendee
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:        make(map[string]*model.User),
		calendars:    make(map[string]*model.Calendar),
		events:       make(map[string]*model.Event),
		recurrences:  make(map[string]*model.Recurrence),
		reminders:    make(map[string]*model.Reminder),
		attendees:    make(map[string]*model.Attendee),
	}
}

var _ Store = (*MemoryStore)(nil)
