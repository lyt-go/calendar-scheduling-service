package handler

import (
	"net/http"
	"time"

	"calendar/internal/model"
	"calendar/pkg/httpx"
)

func (s *Server) registerRecurrenceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/recurrences", s.createRecurrence)
	mux.HandleFunc("GET /api/recurrences", s.listRecurrences)
	mux.HandleFunc("GET /api/recurrences/{id}", s.getRecurrence)
	mux.HandleFunc("PUT /api/recurrences/{id}", s.updateRecurrence)
	mux.HandleFunc("DELETE /api/recurrences/{id}", s.deleteRecurrence)
	mux.HandleFunc("POST /api/events/{id}/occurrences", s.generateOccurrences)
}

type createRecurrenceRequest struct {
	EventID   string    `json:"event_id"`
	Frequency string    `json:"frequency"`
	Interval  int       `json:"interval"`
	Until     time.Time `json:"until,omitempty"`
	Count     int       `json:"count"`
}

func (s *Server) createRecurrence(w http.ResponseWriter, r *http.Request) {
	var req createRecurrenceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rec, err := s.svc.CreateRecurrence(model.Recurrence{
		EventID:   req.EventID,
		Frequency: req.Frequency,
		Interval:  req.Interval,
		Until:     req.Until,
		Count:     req.Count,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, rec)
}

func (s *Server) listRecurrences(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RecurrenceFilter{
		EventID:   r.URL.Query().Get("event_id"),
		Frequency: r.URL.Query().Get("frequency"),
	}
	items, total, err := s.svc.ListRecurrences(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRecurrence(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rec, err := s.svc.GetRecurrence(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rec)
}

type updateRecurrenceRequest struct {
	Frequency string    `json:"frequency"`
	Interval  int       `json:"interval"`
	Until     time.Time `json:"until,omitempty"`
	Count     int       `json:"count"`
}

func (s *Server) updateRecurrence(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateRecurrenceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rec, err := s.svc.UpdateRecurrence(id, model.Recurrence{
		Frequency: req.Frequency,
		Interval:  req.Interval,
		Until:     req.Until,
		Count:     req.Count,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rec)
}

func (s *Server) deleteRecurrence(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteRecurrence(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type occurrencesRequest struct {
	Max int `json:"max"`
}

func (s *Server) generateOccurrences(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req occurrencesRequest
	if err := httpx.Decode(r, &req); err != nil {
		// use default max
		req.Max = 10
	}
	if req.Max <= 0 || req.Max > 100 {
		req.Max = 10
	}
	times, err := s.svc.GenerateOccurrences(id, req.Max)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, times)
}
