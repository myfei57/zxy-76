package reel

import (
	"fmt"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type SpoolService struct {
	store   *store.Store
	bus     *event.Bus
	reg     *ns.Registry
	audit   *audit.Service
	current string
}

func NewSpoolService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *SpoolService {
	return &SpoolService{store: st, bus: bus, reg: reg, audit: au, current: "spool-0"}
}

func (s *SpoolService) EngageNew(id string) error {
	if id == "" {
		return fmt.Errorf("invalid spool id")
	}
	if err := s.store.SaveString("reel.spool.current", id); err != nil {
		return err
	}
	s.current = id
	s.reg.SetState("reel", "new_spool")
	s.audit.Record("reel", "spool_engage", id)
	s.bus.Publish(event.NewSpoolEngaged, id)
	return nil
}

func (s *SpoolService) Current() string {
	return s.current
}

func (s *SpoolService) Restart() error {
	current, ok, err := s.store.LoadString("reel.spool.current")
	if err != nil {
		return err
	}
	if ok {
		s.current = current
	}
	return nil
}
