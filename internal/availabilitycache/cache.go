package availabilitycache

import "calendar/internal/availabilitymodel"

type Cache struct{ view *availabilitymodel.View }

func (c *Cache) Put(view *availabilitymodel.View) { c.view = view }
func (c *Cache) Get() *availabilitymodel.View { return c.view }
