package verifycase

import (
	"testing"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/cal"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/reel"
	"papermill/zxy76/internal/store"
)

func TestPdrCalNipOrder(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	reg := ns.NewRegistry()
	au := audit.New(st)
	nip := cal.NewNipService(st, bus, reg, au)
	if err := nip.Close(); err == nil {
		t.Fatal("nip closed before speed stable")
	}
	speed := reel.NewSpeedService(st, bus, reg, au)
	if err := speed.Stabilize(560); err != nil {
		t.Fatal(err)
	}
	if err := nip.Close(); err != nil {
		t.Fatalf("nip close after stabilize failed: %v", err)
	}
	st2, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus2 := event.New()
	reg2 := ns.NewRegistry()
	au2 := audit.New(st2)
	nip2 := cal.NewNipService(st2, bus2, reg2, au2)
	if err := nip2.Restart(); err != nil {
		t.Fatal(err)
	}
	if err := nip2.Close(); err == nil {
		t.Fatal("nip closed after restart although speed never stabilized")
	}
}
