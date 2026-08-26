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
	// When broke pickup completes the latch must be reset so the next sheet
	// break can be reported and handled. Without this reset ReportBreak keeps
	// rejecting new breaks ("broke handling pending, latch not reset"), broke
	// accumulates and chokes the pulper inlet.
	bus.Subscribe(event.BrokeHandled, func(_ event.Event) {
		service.latch = false
		_ = service.store.SaveBool("reel.broke.latch", false)
		service.handledCount++
		_ = service.store.SaveFloat("reel.broke.handled", float64(service.handledCount))
		service.reg.SetState("reel", "latch_reset")
		service.audit.Record("reel", "latch_reset", "broke handling done")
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
	latch, ok, err := b.store.LoadBool("reel.broke.latch")
	if err != nil {
		return err
	}
	if ok {
		b.latch = latch
	}
	if count, ok, err := b.store.LoadFloat("reel.broke.handled"); err != nil {
		return err
	} else if ok {
		b.handledCount = int(count)
	}
	return nil
}
