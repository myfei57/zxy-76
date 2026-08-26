package verifycase

import (
	"testing"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/broke"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/reel"
	"papermill/zxy76/internal/store"
)

func TestPdrBrokeLatchReset(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	reg := ns.NewRegistry()
	au := audit.New(st)
	brk := reel.NewBreakService(st, bus, reg, au)
	if err := brk.ReportBreak(); err != nil {
		t.Fatal(err)
	}
	pickup := broke.NewPickupService(st, bus, reg, au)
	if err := pickup.PickupDone(); err != nil {
		t.Fatal(err)
	}
	if err := brk.ReportBreak(); err != nil {
		t.Fatalf("second break ignored after pickup: %v", err)
	}
	st2, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus2 := event.New()
	reg2 := ns.NewRegistry()
	au2 := audit.New(st2)
	brk2 := reel.NewBreakService(st2, bus2, reg2, au2)
	if err := brk2.Restart(); err != nil {
		t.Fatal(err)
	}
	if err := brk2.ReportBreak(); err != nil {
		t.Fatalf("break after restart rejected: %v", err)
	}
}
