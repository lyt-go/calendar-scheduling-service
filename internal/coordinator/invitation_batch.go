package coordinator

import (
	"sync"

	"calendar/internal/invitecollector"
	"calendar/internal/inviteconsumer"
	"calendar/internal/inviteproducer"
)

func Execute(batch *inviteproducer.Batch, sender *inviteconsumer.Sender) []inviteconsumer.Receipt {
	receipts := make(chan inviteconsumer.Receipt)
	collected := make(chan []inviteconsumer.Receipt, 1)
	go func() { collected <- invitecollector.Collect(receipts, batch.Scheduled) }()

	var workers sync.WaitGroup
	for _, job := range batch.Jobs {
		job := job
		go func() {
			workers.Add(1)
			defer workers.Done()
			defer func() { sender.Finished <- job.Email }()
			receipt := sender.Send(job)
			select {
			case <-batch.AbortSignal():
				sender.Dropped <- job.Email
			case receipts <- receipt:
			}
		}()
	}
	close(batch.Scheduled)
	workers.Wait()
	return <-collected
}
