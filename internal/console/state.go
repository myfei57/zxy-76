package console

import (
	"time"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/dry"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/press"
	"papermill/zxy76/internal/water"
)

type Snapshot struct {
	Sections           []ns.Section      `json:"sections"`
	StoreKeys          int               `json:"store_keys"`
	Press              press.SectionState `json:"press"`
	DrySpeed           float64           `json:"dry_speed"`
	DryBaseMoisture    float64           `json:"dry_base_moisture"`
	DryMapVersion      int               `json:"dry_map_version"`
	DryDrums           int               `json:"dry_drums"`
	CondensateOK       bool              `json:"condensate_ok"`
	RollLifted         bool              `json:"roll_lifted"`
	CurveGain          float64           `json:"curve_gain"`
	TrapDrained        bool              `json:"trap_drained"`
	SteamValveOpen     bool              `json:"steam_valve_open"`
	SheetStopped       bool              `json:"sheet_stopped"`
	PressureBaseline   float64           `json:"pressure_baseline"`
	RollIsLifted       bool              `json:"roll_is_lifted"`
	PumpLatch          bool              `json:"pump_latch"`
	PickupRate         float64           `json:"pickup_rate"`
	Concentration      float64           `json:"concentration"`
	NipClosed          bool              `json:"nip_closed"`
	NipStable          bool              `json:"nip_stable"`
	CalTarget          float64           `json:"cal_target"`
	ReelSpeedStable    bool              `json:"reel_speed_stable"`
	ReelSpeed          float64           `json:"reel_speed"`
	ReelSpool          string            `json:"reel_spool"`
	TransferSeq        int               `json:"transfer_seq"`
	BrokeLatch         bool              `json:"broke_latch"`
	BrokeHandledCount  int               `json:"broke_handled_count"`
	PickupCount        int               `json:"pickup_count"`
	StopCount          int               `json:"stop_count"`
	TailReady          bool              `json:"tail_ready"`
	ConcentrationAlarm bool              `json:"concentration_alarm"`
	TempTarget         float64           `json:"temp_target"`
	SensorSensors      []string          `json:"sensor_sensors"`
	SensorMap          map[string]int    `json:"sensor_map"`
	ProfilePoints      []dry.BannerPoint `json:"profile_points"`
	DryHeatDemand      float64           `json:"dry_heat_demand"`
	WaterReadings      []water.Reading   `json:"water_readings"`
	WaterBanner        water.Banner      `json:"water_banner"`
	RecentAudit        []audit.Record    `json:"recent_audit"`
	UpdatedAt          time.Time         `json:"updated_at"`
}

func (d Deps) state() Snapshot {
	readings := make(map[string]float64)
	for _, reading := range d.Water.Latest() {
		readings[reading.Sensor] = reading.Value
	}
	return Snapshot{
		Sections:           d.Registry.Sections(),
		StoreKeys:          len(d.Store.List("")),
		Press:              d.Press.State(),
		DrySpeed:           d.DrySpeed.TargetSpeed(),
		DryBaseMoisture:    d.DrySpeed.BaseMoisture(),
		DryMapVersion:      d.Profile.MapVersion(),
		DryDrums:           d.Section.Drums(),
		CondensateOK:       d.Drum.CondensateOK(),
		RollLifted:         d.Sheet.LiftOK(),
		CurveGain:          d.Curve.Gain(),
		TrapDrained:        d.Trap.Drained(),
		SteamValveOpen:     d.Valve.IsOpen(),
		SheetStopped:       d.Close.SheetStopped(),
		PressureBaseline:   d.Pressure.Baseline(),
		RollIsLifted:       d.Roll.IsLifted(),
		PumpLatch:          d.Pump.Latch(),
		PickupRate:         d.Pump.PickupRate(),
		Concentration:      d.Concentrat.Last(),
		NipClosed:          d.Nip.Closed(),
		NipStable:          d.Nip.Stable(),
		CalTarget:          d.CalSection.Target(),
		ReelSpeedStable:    d.ReelSpeed.Stable(),
		ReelSpeed:          d.ReelSpeed.Speed(),
		ReelSpool:          d.Spool.Current(),
		TransferSeq:        d.Transfer.Seq(),
		BrokeLatch:         d.Break.Latch(),
		BrokeHandledCount:  d.Break.HandledCount(),
		PickupCount:        d.Pickup.Count(),
		StopCount:          d.Stop.Stops(),
		TailReady:          d.Tail.Ready(),
		ConcentrationAlarm: d.Alarm.ConcentrationAlarm(),
		TempTarget:         d.TempCtrl.Target(),
		SensorSensors:      d.Sensors.SortedSensors(),
		SensorMap:          d.Sensors.SensorMap(),
		ProfilePoints:      d.Profile.Profile(readings),
		DryHeatDemand:      d.Curve.Heat(d.TempCtrl.Target()),
		WaterReadings:      d.Water.Latest(),
		WaterBanner:        d.Banner.Build(),
		RecentAudit:        d.Audit.List("", d.Config.MaxHistory),
		UpdatedAt:          time.Now(),
	}
}
