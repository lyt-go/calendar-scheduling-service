package gateway

import (
	"context"
	"errors"

	"calendar/internal/requestscope"
)

var ErrTransient = errors.New("calendar gateway temporarily unavailable")

type CalendarClient struct {
	FirstAttempt chan<- string
	RetryGate    <-chan struct{}
	Committed    chan<- string
}

func (c *CalendarClient) Send(job requestscope.Job) error {
	if job.ID == "first" {
		c.FirstAttempt <- job.ID
		<-c.RetryGate
		ctx := requestscope.RetryContext(job)
		if err := ctx.Err(); err != nil {
			return err
		}
		c.Committed <- job.ID
		return nil
	}
	if err := job.Context.Err(); err != nil {
		return err
	}
	c.Committed <- job.ID
	return nil
}

func IsCanceled(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
