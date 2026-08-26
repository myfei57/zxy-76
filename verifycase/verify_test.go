package verifycase

import (
	"testing"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/dry"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/steam"
	"papermill/zxy76/internal/store"
)

func TestPdrSteamCondensateOrder(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	reg := ns.NewRegistry()
	au := audit.New(st)
	drum := dry.NewDrumController(st, bus, reg, au)
	valve := steam.NewValveService(st, bus, reg, au, drum)
	if err := valve.Open(); err == nil {
		t.Fatal("steam valve opened before condensate drained")
	}
	trap := steam.NewTrapService(st, bus, reg, au)
	if _, err := trap.Drain(); err != nil {
		t.Fatal(err)
	}
	if err := valve.Open(); err != nil {
		t.Fatalf("steam valve open after drain failed: %v", err)
	}
	st2, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus2 := event.New()
	reg2 := ns.NewRegistry()
	au2 := audit.New(st2)
	drum2 := dry.NewDrumController(st2, bus2, reg2, au2)
	if err := drum2.Restart(); err != nil {
		t.Fatal(err)
	}
	valve2 := steam.NewValveService(st2, bus2, reg2, au2, drum2)
	if err := valve2.Restart(); err != nil {
		t.Fatal(err)
	}
	if err := valve2.Open(); err == nil {
		t.Fatal("steam valve opened after restart although condensate never drained")
	}
}
