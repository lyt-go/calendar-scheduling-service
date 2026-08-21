package availabilitycache

import "calendar/internal/availabilitymodel"

type Cache struct{ view *availabilitymodel.View }

// Put stores a defensive copy of the supplied view, so subsequent caller
// mutations never leak into the cache.
func (c *Cache) Put(view *availabilitymodel.View) {
	c.view = availabilitymodel.Clone(view)
}

// Get returns a defensive copy of the cached view. Callers may mutate the
// returned pointer freely without corrupting the cache's internal state.
func (c *Cache) Get() *availabilitymodel.View {
	return availabilitymodel.Clone(c.view)
}
