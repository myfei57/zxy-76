package water

import (
	"sort"

	"papermill/zxy76/internal/ns"
)

type Point struct {
	Position int     `json:"position"`
	Moisture float64 `json:"moisture"`
}

type Banner struct {
	Points []Point `json:"points"`
	Count  int     `json:"count"`
}

type BannerProfile struct {
	reg      *ns.Registry
	moisture *MoistureService
}

func NewBannerProfile(reg *ns.Registry, moisture *MoistureService) *BannerProfile {
	return &BannerProfile{reg: reg, moisture: moisture}
}

func (b *BannerProfile) Build() Banner {
	points := make([]Point, 0)
	for _, reading := range b.moisture.Latest() {
		position, ok := b.reg.SensorPosition(reading.Sensor)
		if !ok {
			continue
		}
		points = append(points, Point{Position: position, Moisture: reading.Value})
	}
	sort.Slice(points, func(i, j int) bool {
		return points[i].Position < points[j].Position
	})
	return Banner{Points: points, Count: len(points)}
}
