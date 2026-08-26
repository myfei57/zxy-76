package dry

import (
	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type DrumController struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
}

func NewDrumController(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *DrumController {
	return &DrumController{store: st, bus: bus, reg: reg, audit: au}
}

func (d *DrumController) CondensateOK() bool {
	return true
}

func (d *DrumController) Restart() error {
	return nil
}