package cal

import (

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type NipService struct {
	store  *store.Store
	bus    *event.Bus
	reg    *ns.Registry
	audit  *audit.Service
	stable bool
	closed bool
}

func NewNipService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *NipService {
	return &NipService{store: st, bus: bus, reg: reg, audit: au}
}

func (n *NipService) Close() error {
	if err := n.store.SaveBool("cal.nip.closed", true); err != nil {
		return err
	}
	n.closed = true
	n.reg.SetState("cal", "nip_closed")
	n.audit.Record("cal", "nip_close", "speed stable")
	n.bus.Publish(event.NipClosed, true)
	return nil
}

func (n *NipService) Restart() error {
	value, ok, err := n.store.LoadBool("cal.nip.closed")
	if err != nil {
		return err
	}
	if ok {
		n.closed = value
	}
	return nil
}

func (n *NipService) Closed() bool {
	return n.closed
}

func (n *NipService) Stable() bool {
	return n.stable
}
