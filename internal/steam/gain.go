package steam

import (
	"fmt"
	"math"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type GainService struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
	gain  float64
}

func NewGainService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *GainService {
	return &GainService{store: st, bus: bus, reg: reg, audit: au, gain: 1}
}

func (g *GainService) Recalibrate(raw float64) (float64, error) {
	if raw <= 0 {
		return 0, fmt.Errorf("invalid pressure raw %v", raw)
	}
	gain := math.Round((raw/4.0)*100) / 100
	if gain < 0.2 {
		gain = 0.2
	}
	baseline, err := g.store.SaveBaseline("steam.gain", gain)
	if err != nil {
		return 0, err
	}
	g.gain = gain
	g.reg.SetState("steam", "recalibrated")
	g.audit.Record("steam", "recalibrate", fmt.Sprintf("raw=%.1f gain=%.2f v=%d", raw, gain, baseline.Version))
	g.bus.Publish(event.GainRecalibrated, gain)
	return gain, nil
}

func (g *GainService) Restart() error {
	baseline, ok, err := g.store.LoadBaseline("steam.gain")
	if err != nil {
		return err
	}
	if ok {
		g.gain = baseline.Value
	}
	return nil
}
