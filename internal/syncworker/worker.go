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
	// 首轮调度前若任务已被取消，直接终止，不发起任何重试或结果产出。
	if err := job.Context.Err(); err != nil {
		return
	}
	w.Attempts <- job.ID
	<-w.RetryStart
	// 重试阶段若任务已被取消，则丢弃本次重试，不计数、不写入结果。
	if err := w.Scheduler.Next(job.Context); err != nil {
		return
	}
	w.Attempts <- job.ID
	w.Results <- job.ID
}
