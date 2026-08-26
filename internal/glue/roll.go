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
	r.lifted = true
	r.reg.SetState("glue", "roll_lifted")
	r.audit.Record("glue", "roll_lift", "roll lifted")
	r.bus.Publish(event.RollLifted, true)
	if err := r.store.SaveBool("glue.roll.lifted", true); err != nil {
		return err
	}
	return nil
}

func (r *RollService) Restart() error {
	return nil
}

func (r *RollService) IsLifted() bool {
	return r.lifted
}
