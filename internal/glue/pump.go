package glue

import (
	"errors"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/dry"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type PumpService struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
	guard *dry.SheetGuard
	latch bool
	rate  float64
}

func NewPumpService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service, guard *dry.SheetGuard) *PumpService {
	service := &PumpService{store: st, bus: bus, reg: reg, audit: au, guard: guard, rate: 2.4}
	bus.Subscribe(event.ConcentrationAlarm, func(_ event.Event) {
		service.latch = true
		_ = st.SaveBool("glue.pump.latch", true)
	})
	bus.Subscribe(event.AlarmCleared, func(_ event.Event) {
		service.latch = false
		_ = st.SaveBool("glue.pump.latch", false)
		service.rate = 2.4
		au.Record("glue", "pump_latch_release", "alarm cleared")
	})
	return service
}

func (p *PumpService) Stop() error {
	return p.stop(false)
}

func (p *PumpService) StopEmergency() error {
	return p.stop(true)
}

func (p *PumpService) stop(emergency bool) error {
	if !p.guard.LiftOK() {
		return errors.New("applicator roll not lifted")
	}
	if err := p.store.SaveBool("glue.pump.running", false); err != nil {
		return err
	}
	action := "pump_stop"
	if emergency {
		action = "pump_stop_emergency"
	}
	p.reg.SetState("glue", "pump_stopped")
	p.audit.Record("glue", action, "roll lifted first")
	p.bus.Publish(event.PumpStopped, emergency)
	return nil
}

func (p *PumpService) Latch() bool {
	return p.latch
}

func (p *PumpService) PickupRate() float64 {
	if p.latch {
		return 0
	}
	return p.rate
}

func (p *PumpService) Restart() error {
	latch, ok, err := p.store.LoadBool("glue.pump.latch")
	if err != nil {
		return err
	}
	if ok {
		p.latch = latch
		if !latch {
			p.rate = 2.4
		}
	}
	return nil
}
