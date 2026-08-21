package handler

import (
	"net/http"

	"calendar/internal/model"
	"calendar/pkg/httpx"
)

func (s *Server) registerCalendarRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/calendars", s.createCalendar)
	mux.HandleFunc("GET /api/calendars", s.listCalendars)
	mux.HandleFunc("GET /api/calendars/{id}", s.getCalendar)
	mux.HandleFunc("PUT /api/calendars/{id}", s.updateCalendar)
	mux.HandleFunc("DELETE /api/calendars/{id}", s.deleteCalendar)
}

type createCalendarRequest struct {
	Name        string `json:"name"`
	Color       string `json:"color"`
	OwnerID     string `json:"owner_id"`
	Description string `json:"description"`
}

func (s *Server) createCalendar(w http.ResponseWriter, r *http.Request) {
	var req createCalendarRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateCalendar(model.Calendar{Name: req.Name, Color: req.Color, OwnerID: req.OwnerID, Description: req.Description})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCalendars(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CalendarFilter{
		OwnerID: r.URL.Query().Get("owner_id"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListCalendars(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCalendar(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetCalendar(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateCalendarRequest struct {
	Name        string `json:"name"`
	Color       string `json:"color"`
	OwnerID     string `json:"owner_id"`
	Description string `json:"description"`
}

func (s *Server) updateCalendar(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCalendarRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateCalendar(id, model.Calendar{Name: req.Name, Color: req.Color, OwnerID: req.OwnerID, Description: req.Description})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCalendar(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCalendar(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
