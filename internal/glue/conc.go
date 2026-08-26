package glue

import (
	"math"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type ConcentrationService struct {
	store *store.Store
	reg   *ns.Registry
	audit *audit.Service
	last  float64
}

func NewConcentrationService(st *store.Store, reg *ns.Registry, au *audit.Service) *ConcentrationService {
	return &ConcentrationService{store: st, reg: reg, audit: au}
}

func (c *ConcentrationService) Sample(value float64) float64 {
	c.last = math.Round(value*100) / 100
	_ = c.store.SaveFloat("glue.conc.last", c.last)
	c.audit.Record("glue", "conc_sample", "sampled")
	return c.last
}

func (c *ConcentrationService) Last() float64 {
	return c.last
}
