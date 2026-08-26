package water

import (
	"fmt"
	"sort"
	"time"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type Reading struct {
	Sensor string    `json:"sensor"`
	Value  float64   `json:"value"`
	At     time.Time `json:"at"`
}

type MoistureService struct {
	store *store.Store
	reg   *ns.Registry
	audit *audit.Service
	last  map[string]Reading
}

func NewMoistureService(st *store.Store, reg *ns.Registry, au *audit.Service) *MoistureService {
	return &MoistureService{store: st, reg: reg, audit: au, last: make(map[string]Reading)}
}

func (m *MoistureService) RecordReading(sensor string, value float64) (Reading, error) {
	if value < 0 || value > 100 {
		return Reading{}, fmt.Errorf("invalid moisture %v", value)
	}
	reading := Reading{Sensor: sensor, Value: value, At: time.Now()}
	m.last[sensor] = reading
	if err := m.store.SaveJSON("water.reading."+sensor, reading); err != nil {
		return Reading{}, err
	}
	m.audit.Record("water", "reading", fmt.Sprintf("%s=%.2f", sensor, value))
	return reading, nil
}

func (m *MoistureService) Latest() []Reading {
	keys := make([]string, 0, len(m.last))
	for sensor := range m.last {
		keys = append(keys, sensor)
	}
	sort.Strings(keys)
	out := make([]Reading, 0, len(keys))
	for _, sensor := range keys {
		out = append(out, m.last[sensor])
	}
	return out
}

func (m *MoistureService) Restart() error {
	for _, key := range m.store.List("water.reading.") {
		var reading Reading
		ok, err := m.store.LoadJSON(key, &reading)
		if err != nil {
			return err
		}
		if ok {
			m.last[reading.Sensor] = reading
		}
	}
	return nil
}
