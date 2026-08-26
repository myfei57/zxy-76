package verifycase

import (
	"testing"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/dry"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/glue"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
	"papermill/zxy76/internal/temp"
)

func TestPdrGlueConcLatchRelease(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	reg := ns.NewRegistry()
	au := audit.New(st)
	pump := glue.NewPumpService(st, bus, reg, au, dry.NewSheetGuard(st, bus, reg, au))
	alarm := temp.NewAlarmService(st, bus, reg, au)
	if err := alarm.RaiseConcentration(1.2); err != nil {
		t.Fatal(err)
	}
	if !pump.Latch() {
		t.Fatal("pump latch not set on alarm")
	}
	if err := alarm.Clear(); err != nil {
		t.Fatal(err)
	}
	if pump.Latch() {
		t.Fatal("pump latch not released after alarm clear")
	}
	if pump.PickupRate() == 0 {
		t.Fatal("pickup rate still zero after clear")
	}
}
