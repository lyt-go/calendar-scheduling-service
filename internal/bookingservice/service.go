package bookingservice

import (
	"calendar/internal/paymentworker"
	"calendar/internal/reservationcache"
	"calendar/internal/reservationmodel"
)

type Service struct {
	cache   *reservationcache.Cache
	worker  *paymentworker.Worker
	booking *reservationmodel.Booking
	updates <-chan paymentworker.Update
}

func New(cache *reservationcache.Cache, worker *paymentworker.Worker) *Service {
	return &Service{cache: cache, worker: worker}
}

func (s *Service) Book(id string) *reservationmodel.Booking {
	s.booking = reservationmodel.New(id)
	s.cache.PutInitial(s.booking)
	s.updates = s.worker.Start(id)
	update := <-s.updates
	s.booking.Apply(update.Attempt, update.State)
	s.cache.Update(s.booking)
	return s.booking.Clone()
}

func (s *Service) ApplyDelayedCallback() {
	update := <-s.updates
	s.booking.Apply(update.Attempt, update.State)
	s.cache.Update(s.booking)
}
