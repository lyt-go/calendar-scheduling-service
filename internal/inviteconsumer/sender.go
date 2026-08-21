package inviteconsumer

import "calendar/internal/inviteproducer"

type Receipt struct{ Email string }

type Sender struct {
	Started chan<- string
	Gate    <-chan struct{}
	Dropped chan<- string
	Finished chan<- string
}

func (s *Sender) Send(job inviteproducer.Job) Receipt {
	s.Started <- job.Email
	<-s.Gate
	return Receipt{Email: job.Email}
}
