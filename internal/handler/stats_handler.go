package handler

import (
	"net/http"
	"time"

	"calendar/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/calendar-events", s.statsCalendarEvents)
	mux.HandleFunc("GET /api/stats/event-status", s.statsEventStatus)
	mux.HandleFunc("GET /api/stats/event-day-distribution", s.statsEventDayDistribution)
	mux.HandleFunc("GET /api/stats/event-week-distribution", s.statsEventWeekDistribution)
	mux.HandleFunc("GET /api/stats/attendee-acceptance", s.statsAttendeeAcceptance)
}

func (s *Server) statsCalendarEvents(w http.ResponseWriter, r *http.Request) {
	data, err := s.svc.StatsCalendarEventCounts()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, data)
}

func (s *Server) statsEventStatus(w http.ResponseWriter, r *http.Request) {
	data, err := s.svc.StatsEventStatusDistribution()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, data)
}

func (s *Server) statsEventDayDistribution(w http.ResponseWriter, r *http.Request) {
	calendarID := r.URL.Query().Get("calendar_id")
	var from, to time.Time
	if v := r.URL.Query().Get("from"); v != "" {
		from, _ = time.Parse("2006-01-02", v)
	}
	if v := r.URL.Query().Get("to"); v != "" {
		to, _ = time.Parse("2006-01-02", v)
	}
	data, err := s.svc.StatsEventDayDistribution(calendarID, from, to)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, data)
}

func (s *Server) statsEventWeekDistribution(w http.ResponseWriter, r *http.Request) {
	calendarID := r.URL.Query().Get("calendar_id")
	var from, to time.Time
	if v := r.URL.Query().Get("from"); v != "" {
		from, _ = time.Parse("2006-01-02", v)
	}
	if v := r.URL.Query().Get("to"); v != "" {
		to, _ = time.Parse("2006-01-02", v)
	}
	data, err := s.svc.StatsEventWeekDistribution(calendarID, from, to)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, data)
}

func (s *Server) statsAttendeeAcceptance(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")
	if eventID == "" {
		httpx.BadRequest(w, "event_id 不能为空")
		return
	}
	data, err := s.svc.StatsAttendeeAcceptance(eventID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, data)
}
