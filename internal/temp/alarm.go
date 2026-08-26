package temp

import (
	"fmt"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type AlarmService struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
	conc  bool
}

func NewAlarmService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *AlarmService {
	return &AlarmService{store: st, bus: bus, reg: reg, audit: au}
}

func (a *AlarmService) RaiseConcentration(value float64) error {
	if value <= 0 || value > 5 {
		return fmt.Errorf("invalid concentration %v", value)
	}
	a.conc = true
	if err := a.store.SaveBool("temp.alarm.conc", true); err != nil {
		return err
	}
	a.reg.SetState("temp", "alarm")
	a.audit.Record("temp", "alarm_raise", fmt.Sprintf("conc=%.2f", value))
	a.bus.Publish(event.ConcentrationAlarm, value)
	return nil
}

func (a *AlarmService) Clear() error {
	if err := a.store.SaveBool("temp.alarm.conc", false); err != nil {
		return err
	}
	a.conc = false
	a.reg.SetState("temp", "alarm_clear")
	a.audit.Record("temp", "alarm_clear", "concentration normal")
	a.bus.Publish(event.AlarmCleared, true)
	return nil
}

func (a *AlarmService) Restart() error {
	value, ok, err := a.store.LoadBool("temp.alarm.conc")
	if err != nil {
		return err
	}
	if ok {
		a.conc = value
	}
	return nil
}

func (a *AlarmService) ConcentrationAlarm() bool {
	return a.conc
}
