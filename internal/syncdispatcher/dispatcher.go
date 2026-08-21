package syncdispatcher

import (
	"context"
	"sync"

	"calendar/internal/syncentry"
	"calendar/internal/syncworker"
)

type Dispatcher struct {
	worker    *syncworker.Worker
	Completed chan<- string
	mu        sync.Mutex
	active    int
}

func New(worker *syncworker.Worker, completed chan<- string) *Dispatcher {
	return &Dispatcher{worker: worker, Completed: completed}
}

func (d *Dispatcher) Dispatch(ctx context.Context, id string) {
	d.mu.Lock()
	d.active++
	d.mu.Unlock()
	job := syncentry.New(ctx, id)
	go func() {
		defer func() {
			// 任务结束后先扣减活跃计数，再通知完成，确保 Active() 永远不会
			// 遗漏已结束的任务——停机时不应再看到“有任务没退”。
			d.mu.Lock()
			d.active--
			d.mu.Unlock()
			d.Completed <- id
		}()
		d.worker.Run(job)
	}()
}

func (d *Dispatcher) Active() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.active
}
