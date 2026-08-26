package verifycase

import (
	"testing"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/reel"
	"papermill/zxy76/internal/steam"
	"papermill/zxy76/internal/store"
)

func TestPdrStopOrder(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	reg := ns.NewRegistry()
	au := audit.New(st)
	closeSvc := steam.NewCloseService(st, bus, reg, au)
	if err := closeSvc.Close(); err == nil {
		t.Fatal("steam closed before sheet stopped")
	}
	stop := reel.NewStopService(st, bus, reg, au)
	if err := stop.StopSheet(); err != nil {
		t.Fatal(err)
	}
	if err := closeSvc.Close(); err != nil {
		t.Fatalf("steam close after sheet stop failed: %v", err)
	}
	st2, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus2 := event.New()
	reg2 := ns.NewRegistry()
	au2 := audit.New(st2)
	close2 := steam.NewCloseService(st2, bus2, reg2, au2)
	if err := close2.Restart(); err != nil {
		t.Fatal(err)
	}
	if err := close2.Close(); err == nil {
		t.Fatal("steam closed after restart although sheet never stopped")
	}
}
