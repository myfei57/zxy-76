package dry

import (
	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type DrumController struct {
	store         *store.Store
	bus           *event.Bus
	reg           *ns.Registry
	audit         *audit.Service
	condensateOK  bool
}

func NewDrumController(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *DrumController {
	controller := &DrumController{store: st, bus: bus, reg: reg, audit: au}
	// Drying-section warm-up sequence: condensate must be drained before the
	// steam valve may open. Track the drain event so the valve gate reflects
	// the real drum state instead of always admitting steam.
	bus.Subscribe(event.CondensateDrained, func(_ event.Event) {
		controller.condensateOK = true
	})
	return controller
}

// CondensateOK reports whether condensate has been drained from the drum.
// Opening the steam valve before this is true pushes condensate around the
// drum, causing vibration and bearing temperature rise.
func (d *DrumController) CondensateOK() bool {
	return d.condensateOK
}

func (d *DrumController) Restart() error {
	drained, ok, err := d.store.LoadBool("steam.condensate.drained")
	if err != nil {
		return err
	}
	if ok {
		d.condensateOK = drained
	}
	return nil
}
