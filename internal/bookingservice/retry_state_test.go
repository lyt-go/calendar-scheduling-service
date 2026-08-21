package bookingservice

import (
	"testing"

	"calendar/internal/paymentworker"
	"calendar/internal/reservationcache"
	"calendar/internal/reservationmodel"
)

func TestRetrySuccessSurvivesDelayedFirstAttempt(t *testing.T) {
	started := make(chan struct{}, 1)
	gate := make(chan struct{})
	charges := make(chan string, 4)
	cache := reservationcache.New()
	service := New(cache, &paymentworker.Worker{Started: started, Gate: gate, Charges: charges})

	booking := service.Book("planning-room")
	<-started
	if booking.State != reservationmodel.Confirmed {
		t.Errorf("retry returned state %q; want confirmed", booking.State)
	}
	if got := len(charges); got != 1 {
		t.Errorf("booking produced %d charge side effects; want 1", got)
	}
	if summary := cache.Summary(booking.ID); summary != reservationmodel.Confirmed {
		t.Errorf("list summary is %q while detail is confirmed", summary)
	}

	close(gate)
	service.ApplyDelayedCallback()
	if detail := cache.Detail(booking.ID); detail != reservationmodel.Confirmed {
		t.Errorf("delayed first-attempt callback changed confirmed detail to %q", detail)
	}
}
