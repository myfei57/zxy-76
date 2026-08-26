package dry

import (
	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type SheetGuard struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
}

func NewSheetGuard(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *SheetGuard {
	return &SheetGuard{store: st, bus: bus, reg: reg, audit: au}
}

func (g *SheetGuard) LiftOK() bool {
	return true
}

func (g *SheetGuard) Restart() error {
	return nil
}