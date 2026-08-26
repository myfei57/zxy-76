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

func TestPdrReelTransferOrder(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	reg := ns.NewRegistry()
	au := audit.New(st)
	tail := broke.NewTailService(st, bus, reg, au)
	transfer := reel.NewTransferService(st, bus, reg, au, tail)
	if err := transfer.Change(); err == nil {
		t.Fatal("old spool retracted before new spool engaged")
	}
	if err := transfer.Retry(); err == nil {
		t.Fatal("retry retracted old spool before new spool engaged")
	}
	spool := reel.NewSpoolService(st, bus, reg, au)
	if err := spool.EngageNew("spool-7"); err != nil {
		t.Fatal(err)
	}
	if err := transfer.Change(); err != nil {
		t.Fatalf("change after engagement failed: %v", err)
	}
	st2, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus2 := event.New()
	reg2 := ns.NewRegistry()
	au2 := audit.New(st2)
	tail2 := broke.NewTailService(st2, bus2, reg2, au2)
	if err := tail2.Restart(); err != nil {
		t.Fatal(err)
	}
	transfer2 := reel.NewTransferService(st2, bus2, reg2, au2, tail2)
	if err := transfer2.Change(); err == nil {
		t.Fatal("change after restart without engagement allowed")
	}
}
