package dry

import (
	"fmt"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type SectionService struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
	drums int
}

func NewSectionService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service, drums int) *SectionService {
	return &SectionService{store: st, bus: bus, reg: reg, audit: au, drums: drums}
}

func (s *SectionService) Configure(drums int) error {
	if drums < 4 || drums > 16 {
		return fmt.Errorf("invalid drum count %d", drums)
	}
	s.drums = drums
	if err := s.store.SaveFloat("dry.section.drums", float64(drums)); err != nil {
		return err
	}
	s.reg.SetState("dry", "configured")
	s.audit.Record("dry", "configure", fmt.Sprintf("drums=%d", drums))
	s.bus.Publish(event.SectionReconfigured, drums)
	return nil
}

func (s *SectionService) Drums() int {
	return s.drums
}

func (s *SectionService) Restart() error {
	drums, ok, err := s.store.LoadFloat("dry.section.drums")
	if err != nil {
		return err
	}
	if ok {
		s.drums = int(drums)
	}
	return nil
}
