package daemon

import (
	"context"
	"testing"

	"github.com/mrzor/claude-status/internal/db"
)

func TestSendSnapshotSkipsUnchanged(t *testing.T) {
	d, dbPath := fleetHarness(t, nil)
	hook, err := db.Open(dbPath) // stands in for a hook process
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer hook.Close()
	upsert := func(state string) {
		t.Helper()
		if err := hook.Upsert(db.Session{SessionID: "a", State: state, LastSeenTS: 1, CreatedTS: 1}); err != nil {
			t.Fatalf("upsert: %v", err)
		}
	}
	out := make(chan []db.Session, 1)
	var p pollState
	poll := func() ([]db.Session, bool) {
		d.sendSnapshot(context.Background(), out, &p)
		select {
		case s := <-out:
			return s, true
		default:
			return nil, false
		}
	}

	upsert("working")
	if s, ok := poll(); !ok || len(s) != 1 || s[0].State != "working" {
		t.Fatalf("first poll: sent=%v %+v", ok, s)
	}
	if _, ok := poll(); ok {
		t.Fatal("unchanged poll sent a snapshot")
	}
	upsert("idle")
	if s, ok := poll(); !ok || s[0].State != "idle" {
		t.Fatalf("poll after write: sent=%v %+v", ok, s)
	}
	if _, ok := poll(); ok {
		t.Fatal("unchanged poll after write sent a snapshot")
	}
}
