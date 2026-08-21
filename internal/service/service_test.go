package service

import (
	"testing"
	"time"

	"calendar/internal/config"
	"calendar/internal/model"
	"calendar/internal/store"
	"calendar/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestService_UserCreateAndList(t *testing.T) {
	svc := newTestService()
	u, err := svc.CreateUser(model.User{Name: "Alice", Email: "alice@example.com"})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if u.ID == "" {
		t.Fatalf("user id empty")
	}
	items, total, err := svc.ListUsers(model.UserFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("list users: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("expect 1 user, got total=%d len=%d", total, len(items))
	}
}

func TestService_EventConflictDetection(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Name: "Alice", Email: "a@example.com"})
	c, _ := svc.CreateCalendar(model.Calendar{Name: "Work", Color: "#ff0000", OwnerID: u.ID})
	start := time.Now().Add(time.Hour)
	_, err := svc.CreateEvent(model.Event{CalendarID: c.ID, Title: "Meeting", StartTime: start, EndTime: start.Add(time.Hour)})
	if err != nil {
		t.Fatalf("create first event: %v", err)
	}
	_, err = svc.CreateEvent(model.Event{CalendarID: c.ID, Title: "Meeting2", StartTime: start.Add(30 * time.Minute), EndTime: start.Add(90 * time.Minute)})
	if err == nil {
		t.Fatalf("expect conflict error")
	}
}

func TestService_EventStatusTransition(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Name: "Alice", Email: "a@example.com"})
	c, _ := svc.CreateCalendar(model.Calendar{Name: "Work", Color: "#ff0000", OwnerID: u.ID})
	start := time.Now().Add(time.Hour)
	e, _ := svc.CreateEvent(model.Event{CalendarID: c.ID, Title: "Meeting", StartTime: start, EndTime: start.Add(time.Hour)})
	_, err := svc.TransitionEventStatus(e.ID, model.EventStatusConfirmed)
	if err != nil {
		t.Fatalf("confirm event: %v", err)
	}
	_, err = svc.TransitionEventStatus(e.ID, model.EventStatusPending)
	if err == nil {
		t.Fatalf("expect transition error")
	}
}

func TestService_RecurrenceGenerateOccurrences(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Name: "Alice", Email: "a@example.com"})
	c, _ := svc.CreateCalendar(model.Calendar{Name: "Work", Color: "#ff0000", OwnerID: u.ID})
	start := time.Now().Add(time.Hour)
	e, _ := svc.CreateEvent(model.Event{CalendarID: c.ID, Title: "Daily", StartTime: start, EndTime: start.Add(time.Hour)})
	_, err := svc.CreateRecurrence(model.Recurrence{EventID: e.ID, Frequency: model.RecurrenceDaily, Interval: 1, Count: 5})
	if err != nil {
		t.Fatalf("create recurrence: %v", err)
	}
	occurrences, err := svc.GenerateOccurrences(e.ID, 10)
	if err != nil {
		t.Fatalf("generate occurrences: %v", err)
	}
	if len(occurrences) != 5 {
		t.Fatalf("expect 5 occurrences, got %d", len(occurrences))
	}
}

func TestService_AttendeeStateMachine(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Name: "Alice", Email: "a@example.com"})
	c, _ := svc.CreateCalendar(model.Calendar{Name: "Work", Color: "#ff0000", OwnerID: u.ID})
	start := time.Now().Add(time.Hour)
	e, _ := svc.CreateEvent(model.Event{CalendarID: c.ID, Title: "Meeting", StartTime: start, EndTime: start.Add(time.Hour)})
	a, err := svc.CreateAttendee(model.Attendee{EventID: e.ID, UserID: u.ID})
	if err != nil {
		t.Fatalf("create attendee: %v", err)
	}
	_, err = svc.AcceptAttendee(a.ID)
	if err != nil {
		t.Fatalf("accept attendee: %v", err)
	}
	_, err = svc.DeclineAttendee(a.ID)
	if err == nil {
		t.Fatalf("expect decline error after accepted")
	}
}

func TestService_AttendeeUnique(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Name: "Alice", Email: "a@example.com"})
	c, _ := svc.CreateCalendar(model.Calendar{Name: "Work", Color: "#ff0000", OwnerID: u.ID})
	start := time.Now().Add(time.Hour)
	e, _ := svc.CreateEvent(model.Event{CalendarID: c.ID, Title: "Meeting", StartTime: start, EndTime: start.Add(time.Hour)})
	_, err := svc.CreateAttendee(model.Attendee{EventID: e.ID, UserID: u.ID})
	if err != nil {
		t.Fatalf("create first attendee: %v", err)
	}
	_, err = svc.CreateAttendee(model.Attendee{EventID: e.ID, UserID: u.ID})
	if err == nil {
		t.Fatalf("expect conflict for duplicate attendee")
	}
}

func TestService_BatchCancelEvents(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Name: "Alice", Email: "a@example.com"})
	c, _ := svc.CreateCalendar(model.Calendar{Name: "Work", Color: "#ff0000", OwnerID: u.ID})
	date := time.Now().Add(24 * time.Hour)
	start := time.Date(date.Year(), date.Month(), date.Day(), 10, 0, 0, 0, date.Location())
	svc.CreateEvent(model.Event{CalendarID: c.ID, Title: "M1", StartTime: start, EndTime: start.Add(time.Hour)})
	svc.CreateEvent(model.Event{CalendarID: c.ID, Title: "M2", StartTime: start.Add(2 * time.Hour), EndTime: start.Add(3 * time.Hour)})
	count, err := svc.BatchCancelEventsByDate(c.ID, date)
	if err != nil {
		t.Fatalf("batch cancel: %v", err)
	}
	if count != 2 {
		t.Fatalf("expect 2 cancelled, got %d", count)
	}
}

func TestService_BatchRespondAttendees(t *testing.T) {
	svc := newTestService()
	u1, _ := svc.CreateUser(model.User{Name: "Alice", Email: "a@example.com"})
	u2, _ := svc.CreateUser(model.User{Name: "Bob", Email: "b@example.com"})
	c, _ := svc.CreateCalendar(model.Calendar{Name: "Work", Color: "#ff0000", OwnerID: u1.ID})
	start := time.Now().Add(time.Hour)
	e, _ := svc.CreateEvent(model.Event{CalendarID: c.ID, Title: "Meeting", StartTime: start, EndTime: start.Add(time.Hour)})
	svc.CreateAttendee(model.Attendee{EventID: e.ID, UserID: u1.ID})
	svc.CreateAttendee(model.Attendee{EventID: e.ID, UserID: u2.ID})
	count, err := svc.BatchRespondAttendees(e.ID, []string{u1.ID, u2.ID}, model.AttendeeStatusAccepted)
	if err != nil {
		t.Fatalf("batch respond: %v", err)
	}
	if count != 2 {
		t.Fatalf("expect 2 updated, got %d", count)
	}
}

func TestService_Stats(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Name: "Alice", Email: "a@example.com"})
	c, _ := svc.CreateCalendar(model.Calendar{Name: "Work", Color: "#ff0000", OwnerID: u.ID})
	start := time.Now().Add(time.Hour)
	e, _ := svc.CreateEvent(model.Event{CalendarID: c.ID, Title: "Meeting", StartTime: start, EndTime: start.Add(time.Hour)})
	svc.CreateAttendee(model.Attendee{EventID: e.ID, UserID: u.ID})

	_, err := svc.StatsCalendarEventCounts()
	if err != nil {
		t.Fatalf("stats calendar events: %v", err)
	}
	_, err = svc.StatsEventStatusDistribution()
	if err != nil {
		t.Fatalf("stats event status: %v", err)
	}
	_, err = svc.StatsEventDayDistribution(c.ID, time.Time{}, time.Time{})
	if err != nil {
		t.Fatalf("stats day distribution: %v", err)
	}
	_, err = svc.StatsEventWeekDistribution(c.ID, time.Time{}, time.Time{})
	if err != nil {
		t.Fatalf("stats week distribution: %v", err)
	}
	_, err = svc.StatsAttendeeAcceptance(e.ID)
	if err != nil {
		t.Fatalf("stats attendee acceptance: %v", err)
	}
}
