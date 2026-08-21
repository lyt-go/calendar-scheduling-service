package calendarworker

import (
	"fmt"

	"calendar/internal/identityaudit"
	"calendar/internal/requestpool"
)

type Worker struct {
	Started    chan<- struct{}
	Gate       <-chan struct{}
	Downstream chan<- string
	Audit      *identityaudit.Log
}

func (w *Worker) Enqueue(meta *requestpool.Meta) {
	go func() {
		w.Started <- struct{}{}
		<-w.Gate
		w.Downstream <- fmt.Sprintf("%s/%s", meta.UserID, meta.RequestID)
		w.Audit.Append(meta)
	}()
}
