package steam

import (
	"fmt"
	"time"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type DrainEvent struct {
	At time.Time `json:"at"`
}

type TrapService struct {
	store   *store.Store
	bus     *event.Bus
	reg     *ns.Registry
	audit   *audit.Service
	drained bool
}

func NewTrapService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *TrapService {
	return &TrapService{store: st, bus: bus, reg: reg, audit: au}
}

func (t *TrapService) Drain() (DrainEvent, error) {
	drain := DrainEvent{At: time.Now()}
	t.drained = true
	t.reg.SetState("steam", "drained")
	t.audit.Record("steam", "drain", fmt.Sprintf("at=%s", drain.At.Format(time.RFC3339)))
	t.bus.Publish(event.CondensateDrained, drain)
	if err := t.store.SaveBool("steam.condensate.drained", true); err != nil {
		return DrainEvent{}, err
	}
	return drain, nil
}

func (t *TrapService) Restart() error {
	drained, ok, err := t.store.LoadBool("steam.condensate.drained")
	if err != nil {
		return err
	}
	if ok {
		t.drained = drained
	}
	return nil
}

func (t *TrapService) Drained() bool {
	return t.drained
}
