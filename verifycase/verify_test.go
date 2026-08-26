package verifycase

import (
	"testing"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/dry"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
	"papermill/zxy76/internal/temp"
)

func TestPdrMoistureMapFresh(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	reg := ns.NewRegistry()
	au := audit.New(st)
	sensors := temp.NewSensorService(st, bus, reg, au)
	profile := dry.NewProfileService(st, bus, reg, au)
	section := dry.NewSectionService(st, bus, reg, au, 8)
	if err := section.Configure(8); err != nil {
		t.Fatal(err)
	}
	if len(sensors.SensorMap()) != 8 {
		t.Fatalf("sensor map not rebuilt for 8 drums: %v", sensors.SensorMap())
	}
	points := profile.Profile(map[string]float64{"moisture-02": 41.2, "moisture-07": 43.1})
	if len(points) != 2 {
		t.Fatalf("profile missing sensors after configure: %v", points)
	}
	if err := section.Configure(10); err != nil {
		t.Fatal(err)
	}
	points2 := profile.Profile(map[string]float64{"moisture-09": 43.1})
	if len(points2) != 1 || points2[0].Position != 9 {
		t.Fatalf("new sensor not mapped after reconfigure: %v", points2)
	}
	sensors2 := temp.NewSensorService(st, bus, reg, au)
	if err := sensors2.Restart(); err != nil {
		t.Fatal(err)
	}
	profile2 := dry.NewProfileService(st, bus, reg, au)
	if err := profile2.Restart(); err != nil {
		t.Fatal(err)
	}
	points3 := profile2.Profile(map[string]float64{"moisture-09": 42.0})
	if len(points3) != 1 {
		t.Fatalf("map lost after restart: %v", points3)
	}
}
