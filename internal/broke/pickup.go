package broke

import (
	"fmt"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type PickupService struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
	count int
}

func NewPickupService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *PickupService {
	return &PickupService{store: st, bus: bus, reg: reg, audit: au}
}

func (p *PickupService) PickupDone() error {
	p.count++
	if err := p.store.SaveFloat("broke.pickup.count", float64(p.count)); err != nil {
		return err
	}
	p.reg.SetState("broke", "latch_reset")
	p.audit.Record("broke", "pickup_done", fmt.Sprintf("count=%d", p.count))
	p.bus.Publish(event.BrokeHandled, p.count)
	return nil
}

func (p *PickupService) Count() int {
	return p.count
}

func (p *PickupService) Restart() error {
	count, ok, err := p.store.LoadFloat("broke.pickup.count")
	if err != nil {
		return err
	}
	if ok {
		p.count = int(count)
	}
	return nil
}
