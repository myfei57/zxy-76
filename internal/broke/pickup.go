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
	// Publishing BrokeHandled lets BreakService clear its latch, persist
	// reel.broke.latch=false and bump the handled count. Without this the
	// latch stays set after the first break and the next ReportBreak() is
	// rejected ("broke handling pending, latch not reset"), so broke piles up
	// and chokes the pulper inlet.
	p.count++
	p.reg.SetState("broke", "latch_reset")
	p.audit.Record("broke", "pickup_done", fmt.Sprintf("count=%d", p.count))
	p.bus.Publish(event.BrokeHandled, true)
	return nil
}

func (p *PickupService) Count() int {
	return p.count
}

func (p *PickupService) Restart() error {
	return nil
}
