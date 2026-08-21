package dispatch

import (
	"context"
	"testing"
	"time"

	"calendar/internal/gateway"
)

func TestAbortThenFreshRequestKeepsSeparateLifetimes(t *testing.T) {
	started := make(chan string, 1)
	retry := make(chan struct{})
	committed := make(chan string, 2)
	router := NewRouter(&gateway.CalendarClient{FirstAttempt: started, RetryGate: retry, Committed: committed})

	firstCtx, cancel := context.WithCancel(context.Background())
	firstResult := make(chan error, 1)
	go func() { firstResult <- router.Submit(firstCtx, "first") }()
	<-started
	cancel()
	close(retry)

	if err := <-firstResult; !gateway.IsCanceled(err) {
		t.Fatalf("canceled calendar sync returned %v; want cancellation", err)
	}
	select {
	case id := <-committed:
		t.Fatalf("request returned after cancellation but background commit still happened for %q", id)
	default:
	}

	secondCtx, secondCancel := context.WithTimeout(context.Background(), time.Second)
	defer secondCancel()
	if err := router.Submit(secondCtx, "second"); err != nil {
		t.Fatalf("fresh calendar sync inherited the previous cancellation: %v", err)
	}
	if id := <-committed; id != "second" {
		t.Fatalf("fresh calendar sync committed %q; want second", id)
	}
}
