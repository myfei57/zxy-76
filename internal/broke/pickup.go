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
	p.reg.SetState("broke", "latch_reset")
	p.audit.Record("broke", "pickup_done", fmt.Sprintf("count=%d", p.count))
	return nil
}

func (p *PickupService) Count() int {
	return p.count
}

func (p *PickupService) Restart() error {
	return nil
}
