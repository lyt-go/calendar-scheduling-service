package availabilityservice

import (
	"testing"

	"calendar/internal/availabilitycache"
	"calendar/internal/availabilitymodel"
	"calendar/internal/availabilitystore"
	"calendar/internal/availabilityworker"
)

func TestBackgroundRefreshDoesNotMutatePublishedCalendarViews(t *testing.T) {
	store := availabilitystore.New(&availabilitymodel.View{CalendarID: "team", Labels: []string{"planning"}, Revision: 1})
	cache := &availabilitycache.Cache{}
	service := New(store, cache)
	ui := service.Load()
	started := make(chan struct{}, 1)
	gate := make(chan struct{})
	done := make(chan struct{}, 1)
	worker := &availabilityworker.Worker{Started: started, Gate: gate, Done: done}
	worker.Refresh(ui, store)
	<-started

	readerDone := make(chan struct{})
	close(gate)
	go func() {
		for i := 0; i < 100000; i++ {
			_ = ui.Revision
			_ = ui.Labels[0]
			_ = cache.Get().Labels[0]
			_ = service.Last().Revision
		}
		close(readerDone)
	}()
	<-done
	<-readerDone

	if ui.Labels[0] != "planning" || ui.Revision != 1 {
		t.Errorf("published UI view changed to %q revision %d", ui.Labels[0], ui.Revision)
	}
	if got := cache.Get(); got.Labels[0] != "planning" || got.Revision != 1 {
		t.Errorf("cached view changed to %q revision %d", got.Labels[0], got.Revision)
	}
	if got := store.Get(); got.Labels[0] != "refreshed" || got.Revision != 2 {
		t.Errorf("store refresh is %q revision %d", got.Labels[0], got.Revision)
	}

	ui.Labels[0] = "caller-change"
	if got := service.Last().Labels[0]; got != "planning" {
		t.Errorf("service snapshot changed through caller reference to %q", got)
	}
	stored := store.Get()
	stored.Labels[0] = "external-change"
	if got := store.Get().Labels[0]; got != "refreshed" {
		t.Errorf("store internal view escaped to caller as %q", got)
	}
	cached := cache.Get()
	cached.Labels[0] = "cache-caller-change"
	if got := cache.Get().Labels[0]; got != "planning" {
		t.Errorf("cache internal view escaped to caller as %q", got)
	}
}
