package dry

import (
	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type SheetGuard struct {
	store  *store.Store
	bus    *event.Bus
	reg    *ns.Registry
	audit  *audit.Service
	lifted bool
}

func NewSheetGuard(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *SheetGuard {
	guard := &SheetGuard{store: st, bus: bus, reg: reg, audit: au}
	bus.Subscribe(event.RollLifted, func(_ event.Event) {
		guard.lifted = true
		_ = st.SaveBool("dry.sheet.roll_lifted", true)
		reg.SetState("dry", "roll_lifted")
	})
	return guard
}

func (g *SheetGuard) LiftOK() bool {
	return g.lifted
}

func (g *SheetGuard) Restart() error {
	value, ok, err := g.store.LoadBool("dry.sheet.roll_lifted")
	if err != nil {
		return err
	}
	if ok {
		g.lifted = value
	}
	return nil
}
