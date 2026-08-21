package syncworker

import (
	"calendar/internal/retryscheduler"
	"calendar/internal/syncentry"
)

type Worker struct {
	RetryStart <-chan struct{}
	Attempts   chan<- string
	Results    chan<- string
	Scheduler  *retryscheduler.Scheduler
}

func (w *Worker) Run(job syncentry.Job) {
	w.Attempts <- job.ID
	<-w.RetryStart
	_ = w.Scheduler.Next(job.Context)
	w.Attempts <- job.ID
	w.Results <- job.ID
}
