package service

import (
	"time"

	"calendar/internal/model"
)

type CalendarStats struct {
	CalendarID   string `json:"calendar_id"`
	CalendarName string `json:"calendar_name"`
	EventCount   int    `json:"event_count"`
}

type EventStatusStats struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type DayDistribution struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type WeekDistribution struct {
	Week  string `json:"week"`
	Count int    `json:"count"`
}

type AttendeeAcceptanceStats struct {
	EventID      string  `json:"event_id"`
	Total        int     `json:"total"`
	Accepted     int     `json:"accepted"`
	Declined     int     `json:"declined"`
	Pending      int     `json:"pending"`
	AcceptanceRate float64 `json:"acceptance_rate"`
}

func (s *Service) StatsCalendarEventCounts() ([]CalendarStats, error) {
	calendars := s.store.ListCalendars()
	results := make([]CalendarStats, 0, len(calendars))
	for _, c := range calendars {
		events := s.store.ListEventsByCalendar(c.ID)
		results = append(results, CalendarStats{
			CalendarID:   c.ID,
			CalendarName: c.Name,
			EventCount:   len(events),
		})
	}
	return results, nil
}

func (s *Service) StatsEventStatusDistribution() ([]EventStatusStats, error) {
	all := s.store.ListEvents()
	counts := make(map[string]int)
	for _, e := range all {
		counts[e.Status]++
	}
	results := make([]EventStatusStats, 0)
	for status, count := range counts {
		results = append(results, EventStatusStats{Status: status, Count: count})
	}
	return results, nil
}

func (s *Service) StatsEventDayDistribution(calendarID string, from, to time.Time) ([]DayDistribution, error) {
	all := s.store.ListEventsByCalendar(calendarID)
	counts := make(map[string]int)
	for _, e := range all {
		date := e.StartTime.Format("2006-01-02")
		if (from.IsZero() || !e.StartTime.Before(from)) && (to.IsZero() || !e.StartTime.After(to)) {
			counts[date]++
		}
	}
	results := make([]DayDistribution, 0)
	for date, count := range counts {
		results = append(results, DayDistribution{Date: date, Count: count})
	}
	return results, nil
}

func (s *Service) StatsEventWeekDistribution(calendarID string, from, to time.Time) ([]WeekDistribution, error) {
	all := s.store.ListEventsByCalendar(calendarID)
	counts := make(map[string]int)
	for _, e := range all {
		_, week := e.StartTime.ISOWeek()
		key := e.StartTime.Format("2006") + "-W" + formatWeek(week)
		if (from.IsZero() || !e.StartTime.Before(from)) && (to.IsZero() || !e.StartTime.After(to)) {
			counts[key]++
		}
	}
	results := make([]WeekDistribution, 0)
	for week, count := range counts {
		results = append(results, WeekDistribution{Week: week, Count: count})
	}
	return results, nil
}

func formatWeek(w int) string {
	if w < 10 {
		return "0" + string(rune('0'+w))
	}
	return string(rune('0'+w/10)) + string(rune('0'+w%10))
}

func (s *Service) StatsAttendeeAcceptance(eventID string) (*AttendeeAcceptanceStats, error) {
	attendees := s.store.ListAttendeesByEvent(eventID)
	stats := &AttendeeAcceptanceStats{
		EventID: eventID,
		Total:   len(attendees),
	}
	for _, a := range attendees {
		switch a.Status {
		case model.AttendeeStatusAccepted:
			stats.Accepted++
		case model.AttendeeStatusDeclined:
			stats.Declined++
		case model.AttendeeStatusPending:
			stats.Pending++
		}
	}
	if stats.Total > 0 {
		stats.AcceptanceRate = float64(stats.Accepted) / float64(stats.Total)
	}
	return stats, nil
}
