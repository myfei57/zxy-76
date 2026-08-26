package dry

import (
	"sort"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type BannerPoint struct {
	Sensor   string  `json:"sensor"`
	Position int     `json:"position"`
	Value    float64 `json:"value"`
}

type ProfileService struct {
	store     *store.Store
	bus       *event.Bus
	reg       *ns.Registry
	audit     *audit.Service
	mapVer    int
	positions map[string]int
}

func NewProfileService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *ProfileService {
	service := &ProfileService{
		store:     st,
		bus:       bus,
		reg:       reg,
		audit:     au,
		positions: make(map[string]int),
	}
	bus.Subscribe(event.SensorMapUpdated, func(ev event.Event) {
		payload, ok := ev.Payload.(map[string]int)
		if !ok {
			return
		}
		service.mapVer++
		service.positions = payload
		_ = st.SaveJSON("dry.profile.positions", payload)
		_ = st.SaveFloat("dry.profile.version", float64(service.mapVer))
	})
	return service
}

func (p *ProfileService) Profile(readings map[string]float64) []BannerPoint {
	var points []BannerPoint
	for sensor, value := range readings {
		position, ok := p.positions[sensor]
		if !ok {
			continue
		}
		points = append(points, BannerPoint{Sensor: sensor, Position: position, Value: value})
	}
	sort.Slice(points, func(i, j int) bool {
		return points[i].Position < points[j].Position
	})
	return points
}

func (p *ProfileService) Restart() error {
	var positions map[string]int
	if ok, err := p.store.LoadJSON("dry.profile.positions", &positions); err != nil {
		return err
	} else if ok {
		p.positions = positions
	}
	version, ok, err := p.store.LoadFloat("dry.profile.version")
	if err != nil {
		return err
	}
	if ok {
		p.mapVer = int(version)
	}
	return nil
}

func (p *ProfileService) MapVersion() int {
	return p.mapVer
}
