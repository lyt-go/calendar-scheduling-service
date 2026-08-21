package identitymiddleware

import (
	"calendar/internal/calendarworker"
	"calendar/internal/identityaudit"
	"calendar/internal/requestpool"
)

type Handler struct {
	pool   *requestpool.Pool
	worker *calendarworker.Worker
	audit  *identityaudit.Log
}

func New(pool *requestpool.Pool, worker *calendarworker.Worker, audit *identityaudit.Log) *Handler {
	return &Handler{pool: pool, worker: worker, audit: audit}
}

func (h *Handler) Handle(userID, requestID string, asynchronous bool) {
	meta := h.pool.Get()
	meta.UserID = userID
	meta.RequestID = requestID
	if asynchronous {
		h.worker.Enqueue(meta)
	} else {
		h.audit.Append(meta)
	}
	h.pool.Put(meta)
}
