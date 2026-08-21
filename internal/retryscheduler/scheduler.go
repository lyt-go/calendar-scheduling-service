package retryscheduler

import "context"

type Scheduler struct {
	Entered   chan<- struct{}
	Gate      <-chan struct{}
	scheduled int
}

func (s *Scheduler) Next(_ context.Context) error {
	s.Entered <- struct{}{}
	<-s.Gate
	s.scheduled++
	return nil
}

func (s *Scheduler) Count() int { return s.scheduled }
