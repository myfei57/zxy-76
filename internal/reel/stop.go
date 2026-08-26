package reel

import (
	"fmt"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type StopService struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
	stops int
}

func NewStopService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *StopService {
	return &StopService{store: st, bus: bus, reg: reg, audit: au}
}

func (s *StopService) StopSheet() error {
	s.stops++
	s.reg.SetState("reel", "sheet_stopped")
	s.audit.Record("reel", "sheet_stop", fmt.Sprintf("stops=%d", s.stops))
	s.bus.Publish(event.SheetStopped, s.stops)
	if err := s.store.SaveFloat("reel.sheet.stops", float64(s.stops)); err != nil {
		return err
	}
	return nil
}

func (s *StopService) Restart() error {
	return nil
}

func (s *StopService) Stops() int {
	return s.stops
}
