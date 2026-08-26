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

func TestPdrSteamBaselineFresh(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	reg := ns.NewRegistry()
	au := audit.New(st)
	gainSvc := steam.NewGainService(st, bus, reg, au)
	curve := dry.NewDryingCurve(st, bus, reg, au)
	if curve.Gain() != 1 {
		t.Fatal("initial gain not 1")
	}
	gain, err := gainSvc.Recalibrate(8)
	if err != nil {
		t.Fatal(err)
	}
	if curve.Gain() != gain {
		t.Fatalf("curve gain %.2f want %.2f", curve.Gain(), gain)
	}
	if heat := curve.Heat(40); heat != 80 {
		t.Fatalf("heat demand %.1f want 80", heat)
	}
	gain2 := steam.NewGainService(st, bus, reg, au)
	if err := gain2.Restart(); err != nil {
		t.Fatal(err)
	}
	curve2 := dry.NewDryingCurve(st, bus, reg, au)
	if err := curve2.Restart(); err != nil {
		t.Fatal(err)
	}
	if curve2.Gain() != gain {
		t.Fatalf("gain lost after restart: %.2f want %.2f", curve2.Gain(), gain)
	}
}
