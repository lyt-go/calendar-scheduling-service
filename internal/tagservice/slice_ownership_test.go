package tagservice

import (
	"reflect"
	"testing"

	"calendar/internal/tagcache"
	"calendar/internal/tagexporter"
	"calendar/internal/tagparser"
)

func TestOverlappingTagImportsKeepIndependentSnapshots(t *testing.T) {
	started := make(chan struct{}, 1)
	gate := make(chan struct{})
	output := make(chan string, 1)
	cache := tagcache.New()
	service := New(tagparser.New(), cache, &tagexporter.Exporter{Started: started, Gate: gate, Output: output})

	first := service.Import("planning", []string{"planning", "review"}, true)
	<-started
	service.Import("holiday", []string{"holiday", "travel"}, false)
	close(gate)

	want := []string{"planning", "review"}
	if !reflect.DeepEqual(first, want) {
		t.Errorf("first response changed after the second import: got %v want %v", first, want)
	}
	if cached := cache.Get("planning"); !reflect.DeepEqual(cached, want) {
		t.Errorf("planning cache was overwritten by the next request: got %v want %v", cached, want)
	}
	if exported := <-output; exported != "planning,review" {
		t.Errorf("asynchronous export wrote %q; want planning,review", exported)
	}
}
