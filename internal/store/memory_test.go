package store

import (
	"testing"
	"time"

	"calendar/internal/model"
)

func TestMemoryStore_UserCRUD(t *testing.T) {
	s := NewMemoryStore()
	u := &model.User{ID: "u1", Name: "Alice", Email: "alice@example.com", Status: model.UserStatusActive, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := s.CreateUser(u); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := s.CreateUser(&model.User{ID: "u2", Name: "Bob", Email: "alice@example.com", Status: model.UserStatusActive, CreatedAt: time.Now(), UpdatedAt: time.Now()}); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}
	got, err := s.GetUser("u1")
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if got.Name != "Alice" {
		t.Fatalf("name mismatch")
	}
	if _, err := s.GetUser("u999"); err != ErrNotFound {
		t.Fatalf("expect not found, got %v", err)
	}
	u.Name = "Alice2"
	if err := s.UpdateUser(u); err != nil {
		t.Fatalf("update user: %v", err)
	}
	if err := s.DeleteUser("u1"); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	if _, err := s.GetUser("u1"); err != ErrNotFound {
		t.Fatalf("expect not found after delete, got %v", err)
	}
}

func TestMemoryStore_AttendeeUnique(t *testing.T) {
	s := NewMemoryStore()
	a1 := &model.Attendee{ID: "a1", EventID: "e1", UserID: "u1", Status: model.AttendeeStatusPending, CreatedAt: time.Now()}
	if err := s.CreateAttendee(a1); err != nil {
		t.Fatalf("create attendee: %v", err)
	}
	a2 := &model.Attendee{ID: "a2", EventID: "e1", UserID: "u1", Status: model.AttendeeStatusPending, CreatedAt: time.Now()}
	if err := s.CreateAttendee(a2); err != ErrConflict {
		t.Fatalf("expect conflict, got %v", err)
	}
}

func TestMemoryStore_EventByCalendar(t *testing.T) {
	s := NewMemoryStore()
	e1 := &model.Event{ID: "e1", CalendarID: "c1", Title: "Meeting", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), Status: model.EventStatusPending, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	e2 := &model.Event{ID: "e2", CalendarID: "c1", Title: "Lunch", StartTime: time.Now().Add(2 * time.Hour), EndTime: time.Now().Add(3 * time.Hour), Status: model.EventStatusPending, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	s.CreateEvent(e1)
	s.CreateEvent(e2)
	list := s.ListEventsByCalendar("c1")
	if len(list) != 2 {
		t.Fatalf("expect 2 events, got %d", len(list))
	}
}

func TestMemoryStore_RecurrenceByEvent(t *testing.T) {
	s := NewMemoryStore()
	r := &model.Recurrence{ID: "r1", EventID: "e1", Frequency: model.RecurrenceDaily, Interval: 1, CreatedAt: time.Now()}
	if err := s.CreateRecurrence(r); err != nil {
		t.Fatalf("create recurrence: %v", err)
	}
	got, err := s.GetRecurrenceByEvent("e1")
	if err != nil {
		t.Fatalf("get recurrence by event: %v", err)
	}
	if got.ID != "r1" {
		t.Fatalf("id mismatch")
	}
}
