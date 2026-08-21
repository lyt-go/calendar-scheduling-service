package declineworker

import "calendar/internal/inviterepository"

type Notifier struct{ Sent chan<- string }

func (n *Notifier) Schedule(_ *inviterepository.Tx, attendeeID string) {
	n.Sent <- attendeeID
}
