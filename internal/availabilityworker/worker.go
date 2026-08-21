package availabilityworker

import (
	"calendar/internal/availabilitymodel"
	"calendar/internal/availabilitystore"
)

type Worker struct {
	Started chan<- struct{}
	Gate    <-chan struct{}
	Done    chan<- struct{}
}

// Refresh performs a background store refresh. It builds the refreshed view
// on a private copy so the published view handed to callers is never mutated
// in place; only the store is updated with the new revision.
func (w *Worker) Refresh(view *availabilitymodel.View, store *availabilitystore.Store) {
	go func() {
		w.Started <- struct{}{}
		<-w.Gate
		// Work on a private copy: callers keep reading the published `view`
		// concurrently, so we must never write through it.
		next := availabilitymodel.Clone(view)
		for i := 0; i < 100000; i++ {
			next.Revision = i + 2
			next.Labels[0] = "refreshing"
		}
		next.Revision = 2
		next.Labels[0] = "refreshed"
		store.Update(next)
		w.Done <- struct{}{}
	}()
}
