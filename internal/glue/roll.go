package glue

import (
	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type RollService struct {
	store  *store.Store
	bus    *event.Bus
	reg    *ns.Registry
	audit  *audit.Service
	lifted bool
}

func NewRollService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *RollService {
	return &RollService{store: st, bus: bus, reg: reg, audit: au}
}

func (r *RollService) Lift() error {
	if err := r.store.SaveBool("glue.roll.lifted", true); err != nil {
		return err
	}
	r.lifted = true
	r.reg.SetState("glue", "roll_lifted")
	r.audit.Record("glue", "roll_lift", "roll lifted")
	r.bus.Publish(event.RollLifted, true)
	return nil
}

func (r *RollService) Restart() error {
	value, ok, err := r.store.LoadBool("glue.roll.lifted")
	if err != nil {
		return err
	}
	if ok {
		r.lifted = value
	}
	return nil
}

func (r *RollService) IsLifted() bool {
	return r.lifted
}
