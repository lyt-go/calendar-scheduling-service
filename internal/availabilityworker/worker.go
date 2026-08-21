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

func (w *Worker) Refresh(view *availabilitymodel.View, store *availabilitystore.Store) {
	go func() {
		w.Started <- struct{}{}
		<-w.Gate
		for i := 0; i < 100000; i++ {
			view.Revision = i + 2
			view.Labels[0] = "refreshing"
		}
		view.Revision = 2
		view.Labels[0] = "refreshed"
		store.Update(view)
		w.Done <- struct{}{}
	}()
}
