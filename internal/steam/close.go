package steam

import (
	"errors"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type CloseService struct {
	store        *store.Store
	bus          *event.Bus
	reg          *ns.Registry
	audit        *audit.Service
	sheetStopped bool
}

func NewCloseService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *CloseService {
	service := &CloseService{store: st, bus: bus, reg: reg, audit: au}
	bus.Subscribe(event.SheetStopped, func(_ event.Event) {
		service.sheetStopped = true
	})
	return service
}

func (c *CloseService) Close() error {
	if !c.sheetStopped {
		return errors.New("sheet not stopped")
	}
	if err := c.store.SaveBool("steam.valve.closed", true); err != nil {
		return err
	}
	c.reg.SetState("steam", "steam_closed")
	c.audit.Record("steam", "steam_close", "sheet stopped")
	c.bus.Publish(event.SteamClosed, true)
	return nil
}

func (c *CloseService) Restart() error {
	value, ok, err := c.store.LoadBool("reel.sheet.stopped")
	if err != nil {
		return err
	}
	if ok {
		c.sheetStopped = value
	}
	return nil
}

func (c *CloseService) SheetStopped() bool {
	return c.sheetStopped
}
