package steam

import (
	"errors"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/dry"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type ValveService struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
	drum  *dry.DrumController
	open  bool
}

func NewValveService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service, drum *dry.DrumController) *ValveService {
	return &ValveService{store: st, bus: bus, reg: reg, audit: au, drum: drum}
}

func (v *ValveService) Open() error {
	if !v.drum.CondensateOK() {
		return errors.New("condensate not drained")
	}
	if err := v.store.SaveBool("steam.valve.open", true); err != nil {
		return err
	}
	v.open = true
	v.reg.SetState("steam", "valve_open")
	v.audit.Record("steam", "valve_open", "condensate drained")
	v.bus.Publish(event.ValveOpened, true)
	return nil
}

func (v *ValveService) Close() error {
	if err := v.store.SaveBool("steam.valve.open", false); err != nil {
		return err
	}
	v.open = false
	v.reg.SetState("steam", "valve_closed")
	v.audit.Record("steam", "valve_close", "manual close")
	return nil
}

func (v *ValveService) Restart() error {
	open, ok, err := v.store.LoadBool("steam.valve.open")
	if err != nil {
		return err
	}
	if ok {
		v.open = open
	}
	return nil
}

func (v *ValveService) IsOpen() bool {
	return v.open
}
