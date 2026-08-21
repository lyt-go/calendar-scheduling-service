package handler

import (
	"net/http"

	"calendar/internal/model"
	"calendar/pkg/httpx"
)

func (s *Server) registerAttendeeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/attendees", s.createAttendee)
	mux.HandleFunc("GET /api/attendees", s.listAttendees)
	mux.HandleFunc("GET /api/attendees/{id}", s.getAttendee)
	mux.HandleFunc("PUT /api/attendees/{id}", s.updateAttendee)
	mux.HandleFunc("DELETE /api/attendees/{id}", s.deleteAttendee)
	mux.HandleFunc("POST /api/attendees/{id}/accept", s.acceptAttendee)
	mux.HandleFunc("POST /api/attendees/{id}/decline", s.declineAttendee)
	mux.HandleFunc("POST /api/attendees/batch-respond", s.batchRespondAttendees)
}

type createAttendeeRequest struct {
	EventID string `json:"event_id"`
	UserID  string `json:"user_id"`
	Status  string `json:"status"`
}

func (s *Server) createAttendee(w http.ResponseWriter, r *http.Request) {
	var req createAttendeeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.CreateAttendee(model.Attendee{EventID: req.EventID, UserID: req.UserID, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, a)
}

func (s *Server) listAttendees(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AttendeeFilter{
		EventID: r.URL.Query().Get("event_id"),
		UserID:  r.URL.Query().Get("user_id"),
		Status:  r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListAttendees(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAttendee(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.GetAttendee(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

type updateAttendeeRequest struct {
	Status string `json:"status"`
}

func (s *Server) updateAttendee(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateAttendeeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.UpdateAttendee(id, model.Attendee{Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) deleteAttendee(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteAttendee(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) acceptAttendee(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.AcceptAttendee(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) declineAttendee(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.DeclineAttendee(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

type batchRespondRequest struct {
	EventID string   `json:"event_id"`
	UserIDs []string `json:"user_ids"`
	Status  string   `json:"status"`
}

func (s *Server) batchRespondAttendees(w http.ResponseWriter, r *http.Request) {
	var req batchRespondRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.BatchRespondAttendees(req.EventID, req.UserIDs, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"updated_count": count})
}
