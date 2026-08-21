package reservationcache

import "calendar/internal/reservationmodel"

type Cache struct {
	details   map[string]*reservationmodel.Booking
	summaries map[string]string
}

func New() *Cache {
	return &Cache{details: make(map[string]*reservationmodel.Booking), summaries: make(map[string]string)}
}

func (c *Cache) PutInitial(booking *reservationmodel.Booking) {
	c.details[booking.ID] = booking.Clone()
	c.summaries[booking.ID] = booking.State
}

func (c *Cache) Update(booking *reservationmodel.Booking) {
	c.details[booking.ID] = booking.Clone()
}

func (c *Cache) Detail(id string) string { return c.details[id].State }
func (c *Cache) Summary(id string) string { return c.summaries[id] }
