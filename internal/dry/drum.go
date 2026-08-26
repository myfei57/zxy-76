package dry

import (
	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type DrumController struct {
	store   *store.Store
	bus     *event.Bus
	reg     *ns.Registry
	audit   *audit.Service
	drained bool
}

func NewDrumController(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *DrumController {
	controller := &DrumController{store: st, bus: bus, reg: reg, audit: au}
	bus.Subscribe(event.CondensateDrained, func(_ event.Event) {
		controller.drained = true
		_ = st.SaveBool("dry.drum.condensate", true)
		reg.SetState("dry", "condensate_drained")
	})
	return controller
}

func (d *DrumController) CondensateOK() bool {
	return d.drained
}

func (d *DrumController) Restart() error {
	value, ok, err := d.store.LoadBool("dry.drum.condensate")
	if err != nil {
		return err
	}
	if ok {
		d.drained = value
	}
	return nil
}
