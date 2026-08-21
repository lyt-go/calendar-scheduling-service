package identitymiddleware

import (
	"reflect"
	"testing"

	"calendar/internal/calendarworker"
	"calendar/internal/identityaudit"
	"calendar/internal/requestpool"
)

func TestAsyncCalendarSyncKeepsOriginalRequestIdentity(t *testing.T) {
	started := make(chan struct{}, 1)
	gate := make(chan struct{})
	downstream := make(chan string, 1)
	audit := &identityaudit.Log{}
	worker := &calendarworker.Worker{Started: started, Gate: gate, Downstream: downstream, Audit: audit}
	handler := New(requestpool.New(), worker, audit)

	handler.Handle("alice", "req-1", true)
	<-started
	handler.Handle("bob", "req-2", false)
	close(gate)

	if got := <-downstream; got != "alice/req-1" {
		t.Errorf("alice sync reached downstream as %q", got)
	}
	wantAudit := []string{"bob/req-2", "alice/req-1"}
	if got := audit.Entries(); !reflect.DeepEqual(got, wantAudit) {
		t.Errorf("audit identities are %v; want %v", got, wantAudit)
	}
}
