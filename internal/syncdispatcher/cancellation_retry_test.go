package syncdispatcher

import (
	"context"
	"testing"

	"calendar/internal/retryscheduler"
	"calendar/internal/syncworker"
)

func TestCanceledCalendarSyncStopsBeforeRetryAndShutdown(t *testing.T) {
	retryStart := make(chan struct{})
	schedulerEntered := make(chan struct{}, 1)
	schedulerGate := make(chan struct{})
	attempts := make(chan string, 4)
	results := make(chan string, 2)
	completed := make(chan string, 1)
	scheduler := &retryscheduler.Scheduler{Entered: schedulerEntered, Gate: schedulerGate}
	worker := &syncworker.Worker{RetryStart: retryStart, Attempts: attempts, Results: results, Scheduler: scheduler}
	dispatcher := New(worker, completed)

	ctx, cancel := context.WithCancel(context.Background())
	dispatcher.Dispatch(ctx, "sync-17")
	<-attempts
	cancel()
	close(retryStart)
	<-schedulerEntered
	close(schedulerGate)
	<-completed

	if got := len(attempts) + 1; got != 1 {
		t.Errorf("canceled sync ran %d attempts; want 1", got)
	}
	if got := len(results); got != 0 {
		t.Errorf("canceled sync published %d stale results; want 0", got)
	}
	if got := scheduler.Count(); got != 0 {
		t.Errorf("scheduler kept %d retries after cancellation", got)
	}
	if got := dispatcher.Active(); got != 0 {
		t.Errorf("shutdown still sees %d active sync workers", got)
	}
}
