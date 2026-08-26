package press

import (
	"errors"
	"fmt"
	"time"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type Snapshot struct {
	Seq      int       `json:"seq"`
	Moisture float64   `json:"moisture"`
	At       time.Time `json:"at"`
}

type Dewaterer struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
	seq   int
	last  float64
}

func New(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *Dewaterer {
	return &Dewaterer{store: st, bus: bus, reg: reg, audit: au}
}

func (d *Dewaterer) Dewater(amount float64) (Snapshot, error) {
	if amount < 0 || amount > 10 {
		return Snapshot{}, errors.New("invalid dewatering amount")
	}
	d.seq++
	moisture := 48.0 - amount*2.5
	if moisture < 30 {
		moisture = 30
	}
	snapshot := Snapshot{Seq: d.seq, Moisture: moisture, At: time.Now()}
	if err := d.store.SaveJSON("press.moisture", snapshot); err != nil {
		d.seq--
		return Snapshot{}, err
	}
	d.last = snapshot.Moisture
	d.reg.SetState("press", "dewatered")
	d.audit.Record("press", "dewater", fmt.Sprintf("seq=%d moisture=%.2f", snapshot.Seq, snapshot.Moisture))
	d.bus.Publish(event.DewaterPersisted, snapshot)
	return snapshot, nil
}

func (d *Dewaterer) Restart() error {
	var snapshot Snapshot
	ok, err := d.store.LoadJSON("press.moisture", &snapshot)
	if err != nil {
		return err
	}
	if ok {
		d.seq = snapshot.Seq
		d.last = snapshot.Moisture
	}
	return nil
}
