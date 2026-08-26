package verifycase

import (
	"testing"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/dry"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/glue"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

func TestPdrGlueStopOrder(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	reg := ns.NewRegistry()
	au := audit.New(st)
	guard := dry.NewSheetGuard(st, bus, reg, au)
	pump := glue.NewPumpService(st, bus, reg, au, guard)
	if err := pump.Stop(); err == nil {
		t.Fatal("glue pump stopped before roll lifted")
	}
	if err := pump.StopEmergency(); err == nil {
		t.Fatal("emergency pump stop before roll lifted")
	}
	roll := glue.NewRollService(st, bus, reg, au)
	if err := roll.Lift(); err != nil {
		t.Fatal(err)
	}
	if err := pump.Stop(); err != nil {
		t.Fatalf("pump stop after roll lift failed: %v", err)
	}
	st2, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus2 := event.New()
	reg2 := ns.NewRegistry()
	au2 := audit.New(st2)
	guard2 := dry.NewSheetGuard(st2, bus2, reg2, au2)
	if err := guard2.Restart(); err != nil {
		t.Fatal(err)
	}
	pump2 := glue.NewPumpService(st2, bus2, reg2, au2, guard2)
	if err := pump2.Stop(); err == nil {
		t.Fatal("pump stopped after restart although roll never lifted")
	}
}
