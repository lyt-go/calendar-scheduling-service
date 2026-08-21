package responseflow

import (
	"errors"
	"testing"

	"calendar/internal/declineworker"
	"calendar/internal/inviteadapter"
	"calendar/internal/inviterepository"
)

func TestPolicyDeclineRollsBackWithoutRetryingNotifications(t *testing.T) {
	repo := inviterepository.New()
	notifications := make(chan string, 4)
	service := New(repo, &declineworker.Notifier{Sent: notifications})

	err := service.Decline("attendee-42")
	if !errors.Is(err, inviteadapter.ErrInvitationDeclined) {
		t.Errorf("decline returned unclassified error %v", err)
	}
	if repo.Exists("attendee-42") {
		t.Errorf("rejected attendee was committed instead of rolled back")
	}
	if got := len(notifications); got != 0 {
		t.Errorf("rejected operation sent %d notifications; want 0", got)
	}
}
