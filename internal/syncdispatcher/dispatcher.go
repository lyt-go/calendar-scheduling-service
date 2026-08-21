package syncdispatcher

import (
	"context"

	"calendar/internal/syncentry"
	"calendar/internal/syncworker"
)

type Dispatcher struct {
	worker    *syncworker.Worker
	Completed chan<- string
	active    int
}

func New(worker *syncworker.Worker, completed chan<- string) *Dispatcher {
	return &Dispatcher{worker: worker, Completed: completed}
}

func (d *Dispatcher) Dispatch(ctx context.Context, id string) {
	d.active++
	job := syncentry.New(ctx, id)
	go func() {
		d.worker.Run(job)
		d.Completed <- id
	}()
}

func (d *Dispatcher) Active() int { return d.active }
