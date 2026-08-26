package steam

import (
	"math"
	"time"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type PressureReading struct {
	Value  float64   `json:"value"`
	Offset float64   `json:"offset"`
	At     time.Time `json:"at"`
}

type PressureService struct {
	store *store.Store
	reg   *ns.Registry
	audit *audit.Service
	base  float64
}

func NewPressureService(st *store.Store, reg *ns.Registry, au *audit.Service) *PressureService {
	return &PressureService{store: st, reg: reg, audit: au, base: 4}
}

func (p *PressureService) Read(value float64) PressureReading {
	reading := PressureReading{
		Value:  value,
		Offset: math.Round((value-p.base)*10) / 10,
		At:     time.Now(),
	}
	_ = p.store.SaveJSON("steam.pressure.last", reading)
	p.reg.SetState("steam", "pressure_ok")
	p.audit.Record("steam", "pressure", "reading")
	return reading
}

func (p *PressureService) Baseline() float64 {
	return p.base
}
