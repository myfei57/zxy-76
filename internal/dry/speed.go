package dry

import (
	"errors"
	"fmt"
	"math"
	"time"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/press"
	"papermill/zxy76/internal/store"
)

type SpeedPlan struct {
	Speed    float64   `json:"speed"`
	Moisture float64   `json:"moisture"`
	Seq      int       `json:"seq"`
	At       time.Time `json:"at"`
}

type SpeedControl struct {
	store        *store.Store
	bus          *event.Bus
	reg          *ns.Registry
	audit        *audit.Service
	baseMoisture float64
	targetSpeed  float64
}

func NewSpeedControl(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *SpeedControl {
	return &SpeedControl{store: st, bus: bus, reg: reg, audit: au, baseMoisture: 48}
}

func (s *SpeedControl) SpeedUp(moisture float64) (SpeedPlan, error) {
	var snapshot press.Snapshot
	ok, err := s.store.LoadJSON("press.moisture", &snapshot)
	if err != nil {
		return SpeedPlan{}, err
	}
	if !ok {
		return SpeedPlan{}, errors.New("press dewatering not persisted")
	}
	if math.Abs(snapshot.Moisture-moisture) > 0.01 {
		return SpeedPlan{}, fmt.Errorf(
			"moisture %.2f does not match persisted dewatering %.2f",
			moisture,
			snapshot.Moisture,
		)
	}
	s.baseMoisture = snapshot.Moisture
	s.targetSpeed = 420 + (48-snapshot.Moisture)*15
	plan := SpeedPlan{
		Speed:    s.targetSpeed,
		Moisture: snapshot.Moisture,
		Seq:      snapshot.Seq,
		At:       time.Now(),
	}
	if err := s.store.SaveJSON("dry.speed", plan); err != nil {
		return SpeedPlan{}, err
	}
	s.reg.SetState("dry", "speeding")
	s.audit.Record("dry", "speed_up", fmt.Sprintf("speed=%.1f moisture=%.2f", plan.Speed, plan.Moisture))
	s.bus.Publish(event.SpeedRaised, plan)
	return plan, nil
}

func (s *SpeedControl) Restart() error {
	var snapshot press.Snapshot
	if ok, err := s.store.LoadJSON("press.moisture", &snapshot); err != nil {
		return err
	} else if ok {
		s.baseMoisture = snapshot.Moisture
	}
	var plan SpeedPlan
	if ok, err := s.store.LoadJSON("dry.speed", &plan); err != nil {
		return err
	} else if ok {
		s.targetSpeed = plan.Speed
		s.baseMoisture = plan.Moisture
	}
	return nil
}

func (s *SpeedControl) ResumeSpeed() (SpeedPlan, error) {
	if s.baseMoisture <= 0 {
		return SpeedPlan{}, errors.New("no moisture baseline restored")
	}
	plan := SpeedPlan{Speed: s.targetSpeed, Moisture: s.baseMoisture, At: time.Now()}
	if plan.Speed <= 0 {
		plan.Speed = 420 + (48-s.baseMoisture)*15
	}
	s.reg.SetState("dry", "resumed")
	return plan, nil
}

func (s *SpeedControl) TargetSpeed() float64 {
	return s.targetSpeed
}

func (s *SpeedControl) BaseMoisture() float64 {
	return s.baseMoisture
}
