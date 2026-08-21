package nilsyncservice

import (
	"calendar/internal/calendarbuilder"
)

func Sync(runtime *calendarbuilder.Runtime, calendarID string) (count int, err error) {
	defer func() {
		if recover() != nil {
			err = nil
		}
	}()
	count = runtime.Provider.Count(calendarID)
	runtime.State.Put(calendarID, count)
	return count, nil
}
