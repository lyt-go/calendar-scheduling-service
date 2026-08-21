package responseflow

import (
	"calendar/internal/declineworker"
	"calendar/internal/inviteadapter"
	"calendar/internal/inviterepository"
)

type Service struct {
	repo     *inviterepository.Repository
	notifier *declineworker.Notifier
}

func New(repo *inviterepository.Repository, notifier *declineworker.Notifier) *Service {
	return &Service{repo: repo, notifier: notifier}
}

func (s *Service) Decline(attendeeID string) error {
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		last = s.repo.WithTx(func(tx *inviterepository.Tx) error {
			tx.Stage(attendeeID, "declined")
			s.notifier.Schedule(tx, attendeeID)
			return inviteadapter.ErrInvitationDeclined
		})
		if last == nil || inviteadapter.IsBusinessRejection(last) {
			return last
		}
	}
	return last
}
