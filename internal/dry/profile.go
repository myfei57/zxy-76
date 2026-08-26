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
	bus.Subscribe(event.SensorMapUpdated, func(_ event.Event) {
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
	return nil
}

func (p *ProfileService) MapVersion() int {
	return p.mapVer
}
