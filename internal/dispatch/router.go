package dispatch

import (
	"context"
	"sync"

	"calendar/internal/gateway"
	"calendar/internal/requestscope"
)

type Router struct {
	client *gateway.CalendarClient
	mu     sync.Mutex
	ctx    context.Context
}

func NewRouter(client *gateway.CalendarClient) *Router {
	return &Router{client: client}
}

func (r *Router) Submit(ctx context.Context, id string) error {
	r.mu.Lock()
	if r.ctx == nil {
		r.ctx = ctx
	}
	job := requestscope.New(r.ctx, id)
	r.mu.Unlock()
	return r.client.Send(job)
}
