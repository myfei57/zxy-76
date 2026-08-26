package broke

import (
	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type TailService struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
	ready bool
}

func NewTailService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *TailService {
	service := &TailService{store: st, bus: bus, reg: reg, audit: au}
	bus.Subscribe(event.NewSpoolEngaged, func(_ event.Event) {
		_ = service.MarkReady()
	})
	return service
}

func (t *TailService) MarkReady() error {
	if err := t.store.SaveBool("broke.tail.ready", true); err != nil {
		return err
	}
	t.ready = true
	t.reg.SetState("broke", "tail_ready")
	t.audit.Record("broke", "tail_ready", "new spool engaged")
	t.bus.Publish(event.TailReady, true)
	return nil
}

func (t *TailService) Ready() bool {
	return t.ready
}

func (t *TailService) Restart() error {
	value, ok, err := t.store.LoadBool("broke.tail.ready")
	if err != nil {
		return err
	}
	if ok {
		t.ready = value
	}
	return nil
}
