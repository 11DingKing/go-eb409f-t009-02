package service

import (
	"errors"
	"testing"

	"github.com/ejinagrid/ejinagrid/internal/domain"
	"github.com/ejinagrid/ejinagrid/internal/store"
)

// TestGridSync_InitiateWithUnknownBlackStartReportsNotFound checks what happens
// when a grid-sync operation is initiated against a black-start id that does
// not exist: the call must report a not-found error instead of crashing.
func TestGridSync_InitiateWithUnknownBlackStartReportsNotFound(t *testing.T) {
	d, _ := newTestDispatch(t)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("initiating a grid sync for an unknown black start panicked: %v", r)
		}
	}()

	g, err := d.InitiateGridSync("bs-does-not-exist", domain.DefaultSyncThresholds)
	if err == nil {
		t.Fatalf("expected an error, got grid sync %+v", g)
	}
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("errors.Is(err, store.ErrNotFound) = false, err = %v", err)
	}

	// A grid sync bound to a completed black start must still work.
	bs, err := d.RequestBlackStart([]string{"c1"}, "ops")
	if err != nil {
		t.Fatalf("request black start: %v", err)
	}
	if _, err := d.AuthorizeBlackStart(bs.ID, domain.AuthRoleDutyOfficer, "duty-1"); err != nil {
		t.Fatalf("duty auth: %v", err)
	}
	if _, err := d.AuthorizeBlackStart(bs.ID, domain.AuthRoleMaintenanceLead, "maint-1"); err != nil {
		t.Fatalf("maint auth: %v", err)
	}
	if _, err := d.ExecuteBlackStart(t.Context(), bs.ID); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if _, err := d.InitiateGridSync(bs.ID, domain.DefaultSyncThresholds); err != nil {
		t.Fatalf("initiate grid sync for a completed black start: %v", err)
	}
}
