package dry

import (
	"math"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type DryingCurve struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
	gain  float64
}

func NewDryingCurve(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *DryingCurve {
	curve := &DryingCurve{store: st, bus: bus, reg: reg, audit: au, gain: 1}
	bus.Subscribe(event.GainRecalibrated, func(_ event.Event) {
	})
	return curve
}

func (c *DryingCurve) Gain() float64 {
	return c.gain
}

func (c *DryingCurve) Heat(target float64) float64 {
	demand := target * c.gain
	if demand > 100 {
		demand = 100
	}
	return math.Round(demand*10) / 10
}

func (c *DryingCurve) Restart() error {
	return nil
}
