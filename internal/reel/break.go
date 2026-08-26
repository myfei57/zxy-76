package reel

import (
	"errors"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type BreakService struct {
	store        *store.Store
	bus          *event.Bus
	reg          *ns.Registry
	audit        *audit.Service
	latch        bool
	handledCount int
}

func NewBreakService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *BreakService {
	service := &BreakService{store: st, bus: bus, reg: reg, audit: au}
	bus.Subscribe(event.BrokeHandled, func(_ event.Event) {
		service.latch = false
		_ = st.SaveBool("reel.broke.latch", false)
		service.handledCount++
		_ = st.SaveFloat("reel.broke.handled_count", float64(service.handledCount))
	})
	return service
}

func (b *BreakService) ReportBreak() error {
	if b.latch {
		return errors.New("broke handling pending, latch not reset")
	}
	if err := b.store.SaveBool("reel.broke.latch", true); err != nil {
		return err
	}
	b.latch = true
	b.reg.SetState("reel", "break_reported")
	b.audit.Record("reel", "break_report", "sheet break")
	b.bus.Publish(event.BreakReported, true)
	return nil
}

func (b *BreakService) Latch() bool {
	return b.latch
}

func (b *BreakService) HandledCount() int {
	return b.handledCount
}

func (b *BreakService) Restart() error {
	value, ok, err := b.store.LoadBool("reel.broke.latch")
	if err != nil {
		return err
	}
	if ok {
		b.latch = value
	}
	count, ok, err := b.store.LoadFloat("reel.broke.handled_count")
	if err != nil {
		return err
	}
	if ok {
		b.handledCount = int(count)
	}
	return nil
}
