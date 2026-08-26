package temp

import (
	"fmt"
	"sort"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type SensorService struct {
	store   *store.Store
	bus     *event.Bus
	reg     *ns.Registry
	audit   *audit.Service
	entries map[string]int
}

func NewSensorService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *SensorService {
	service := &SensorService{store: st, bus: bus, reg: reg, audit: au, entries: make(map[string]int)}
	bus.Subscribe(event.SectionReconfigured, func(ev event.Event) {
		drums, ok := ev.Payload.(int)
		if !ok {
			return
		}
		_ = service.RebuildMap(drums)
	})
	return service
}

func (s *SensorService) RebuildMap(drums int) error {
	if drums < 4 || drums > 16 {
		return fmt.Errorf("invalid drum count %d", drums)
	}
	entries := make(map[string]int, drums)
	for index := 0; index < drums; index++ {
		entries[fmt.Sprintf("moisture-%02d", index)] = index
	}
	s.entries = entries
	if err := s.store.SaveJSON("temp.sensor.map", entries); err != nil {
		return err
	}
	s.reg.SetState("temp", "map_rebuilt")
	s.audit.Record("temp", "sensor_map", fmt.Sprintf("drums=%d", drums))
	s.bus.Publish(event.SensorMapUpdated, entries)
	return nil
}

func (s *SensorService) SensorMap() map[string]int {
	out := make(map[string]int, len(s.entries))
	for id, position := range s.entries {
		out[id] = position
	}
	return out
}

func (s *SensorService) Restart() error {
	var entries map[string]int
	ok, err := s.store.LoadJSON("temp.sensor.map", &entries)
	if err != nil {
		return err
	}
	if ok {
		s.entries = entries
	}
	return nil
}

func (s *SensorService) SortedSensors() []string {
	ids := make([]string, 0, len(s.entries))
	for id := range s.entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
