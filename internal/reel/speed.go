package reel

import (
	"fmt"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type SpeedService struct {
	store  *store.Store
	bus    *event.Bus
	reg    *ns.Registry
	audit  *audit.Service
	stable bool
	speed  float64
}

func NewSpeedService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *SpeedService {
	return &SpeedService{store: st, bus: bus, reg: reg, audit: au}
}

func (s *SpeedService) Stabilize(speed float64) error {
	if speed <= 0 {
		return fmt.Errorf("invalid line speed %v", speed)
	}
	if err := s.store.SaveBool("reel.speed.stable", true); err != nil {
		return err
	}
	s.stable = true
	s.speed = speed
	s.reg.SetState("reel", "speed_stable")
	s.audit.Record("reel", "speed_stabilize", fmt.Sprintf("speed=%.1f", speed))
	s.bus.Publish(event.SpeedStable, speed)
	return nil
}

func (s *SpeedService) Stable() bool {
	return s.stable
}

func (s *SpeedService) Speed() float64 {
	return s.speed
}

func (s *SpeedService) Restart() error {
	value, ok, err := s.store.LoadBool("reel.speed.stable")
	if err != nil {
		return err
	}
	if ok {
		s.stable = value
	}
	return nil
}
