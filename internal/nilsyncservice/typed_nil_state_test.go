package nilsyncservice

import (
	"testing"

	"calendar/internal/calendarbuilder"
	"calendar/internal/providerloader"
	"calendar/internal/syncstate"
)

func TestDefaultProviderBuildsUsableRuntimeAndPersistsSyncState(t *testing.T) {
	provider := providerloader.Load("")
	if !providerloader.Usable(provider) {
		t.Errorf("default provider is not usable")
	}
	runtime, err := calendarbuilder.Build(provider)
	if err != nil {
		t.Fatalf("default runtime build returned %v", err)
	}
	if runtime.State == nil || !runtime.State.Ready() {
		t.Errorf("default runtime has an uninitialized sync state")
	}

	count, err := Sync(runtime, "team")
	if err != nil {
		t.Errorf("default team sync returned %v", err)
	}
	if count != 2 {
		t.Errorf("default team sync returned %d events; want 2", count)
	}
	if cached, ok := runtime.State.Get("team"); !ok || cached != 2 {
		t.Errorf("team sync state is count=%d present=%v; want count=2 present=true", cached, ok)
	}

	var broken *providerloader.MemoryProvider
	brokenRuntime := &calendarbuilder.Runtime{Provider: broken, State: syncstate.New()}
	if _, err := Sync(brokenRuntime, "broken"); err == nil {
		t.Errorf("typed-nil provider was accepted and reported success")
	}
}
