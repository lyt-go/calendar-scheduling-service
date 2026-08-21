package batchimport

import (
	"reflect"
	"testing"

	"calendar/internal/batchaudit"
	"calendar/internal/batchrepository"
	"calendar/internal/resourcepool"
)

func TestCalendarBatchImportsEveryItemAndReleasesHandles(t *testing.T) {
	pool := resourcepool.New(2)
	repo := batchrepository.New()
	audit := &batchaudit.Recorder{}
	service := New(pool, repo, audit)
	names := []string{"standup", "review", "retro"}

	if err := service.Import(names); err != nil {
		t.Errorf("three-item import returned %v", err)
	}
	if got := repo.Names(); !reflect.DeepEqual(got, names) {
		t.Errorf("import reported success with stored names %v; want %v", got, names)
	}
	if got := audit.LastCommitted(); got != len(names) {
		t.Errorf("success audit recorded %d items; want %d", got, len(names))
	}
	if got := pool.InUse(); got != 0 {
		t.Errorf("batch returned with %d handles still in use", got)
	}
}
