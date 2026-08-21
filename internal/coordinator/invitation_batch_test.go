package coordinator

import (
	"testing"

	"calendar/internal/inviteconsumer"
	"calendar/internal/inviteproducer"
)

func TestBatchWaitsForAllInvitationReceipts(t *testing.T) {
	emails := []string{"a@example.com", "b@example.com", "c@example.com"}
	started := make(chan string, len(emails))
	gate := make(chan struct{})
	dropped := make(chan string, len(emails))
	finished := make(chan string, len(emails))
	sender := &inviteconsumer.Sender{Started: started, Gate: gate, Dropped: dropped, Finished: finished}
	result := make(chan []inviteconsumer.Receipt, 1)
	go func() { result <- Execute(inviteproducer.New(emails), sender) }()

	for range emails {
		<-started
	}
	var receipts []inviteconsumer.Receipt
	early := false
	select {
	case got := <-result:
		receipts = got
		early = true
	default:
	}

	close(gate)
	if !early {
		receipts = <-result
	}
	for range emails {
		<-finished
	}
	if early {
		t.Errorf("batch reported completion before workers were released")
	}
	if len(receipts) != len(emails) {
		t.Errorf("batch returned %d receipts; want %d", len(receipts), len(emails))
	}
	select {
	case email := <-dropped:
		t.Errorf("invitation for %s was dropped after completion was reported", email)
	default:
	}
}
