package temp

import (
	"fmt"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type ControlService struct {
	store  *store.Store
	reg    *ns.Registry
	audit  *audit.Service
	target float64
}

func NewControlService(st *store.Store, reg *ns.Registry, au *audit.Service) *ControlService {
	return &ControlService{store: st, reg: reg, audit: au, target: 95}
}

func (c *ControlService) SetTarget(value float64) error {
	if value < 50 || value > 130 {
		return fmt.Errorf("invalid target temperature %v", value)
	}
	c.target = value
	if err := c.store.SaveFloat("temp.control.target", value); err != nil {
		return err
	}
	c.reg.SetState("temp", "target_set")
	c.audit.Record("temp", "target", fmt.Sprintf("target=%.1f", value))
	return nil
}

func (c *ControlService) Target() float64 {
	return c.target
}

func (c *ControlService) Restart() error {
	target, ok, err := c.store.LoadFloat("temp.control.target")
	if err != nil {
		return err
	}
	if ok {
		c.target = target
	}
	return nil
}
