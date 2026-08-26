package console

import (
	"encoding/json"
	"net/http"
	"strconv"

	"papermill/zxy76/internal/steam"
	"papermill/zxy76/internal/water"
)

type apiError struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func readJSON(r *http.Request, target any) error {
	return json.NewDecoder(r.Body).Decode(target)
}

type dewaterRequest struct {
	Amount float64 `json:"amount"`
}

func (d Deps) handleDewater(w http.ResponseWriter, r *http.Request) {
	var req dewaterRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	snapshot, err := d.Press.Dewater(req.Amount)
	if err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, snapshot)
}

type speedRequest struct {
	Moisture float64 `json:"moisture"`
}

func (d Deps) handleSpeedUp(w http.ResponseWriter, r *http.Request) {
	var req speedRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	plan, err := d.DrySpeed.SpeedUp(req.Moisture)
	if err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

type configureRequest struct {
	Drums int `json:"drums"`
}

func (d Deps) handleConfigure(w http.ResponseWriter, r *http.Request) {
	var req configureRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	if err := d.Section.Configure(req.Drums); err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"drums": req.Drums})
}

func (d Deps) handleDrain(w http.ResponseWriter, _ *http.Request) {
	drain, err := d.Trap.Drain()
	if err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, drain)
}

type valveRequest struct {
	Action string `json:"action"`
}

func (d Deps) handleValve(w http.ResponseWriter, r *http.Request) {
	var req valveRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	var err error
	if req.Action == "open" {
		err = d.Valve.Open()
	} else {
		err = d.Valve.Close()
	}
	if err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"open": d.Valve.IsOpen()})
}

type recalibrateRequest struct {
	Raw float64 `json:"raw"`
}

func (d Deps) handleRecalibrate(w http.ResponseWriter, r *http.Request) {
	var req recalibrateRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	gain, err := d.Gain.Recalibrate(req.Raw)
	if err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"gain": gain})
}

func (d Deps) handleSteamClose(w http.ResponseWriter, _ *http.Request) {
	if err := d.Close.Close(); err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"closed": true})
}

func (d Deps) handleLift(w http.ResponseWriter, _ *http.Request) {
	if err := d.Roll.Lift(); err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"lifted": true})
}

type stopRequest struct {
	Mode string `json:"mode"`
}

func (d Deps) handlePumpStop(w http.ResponseWriter, r *http.Request) {
	var req stopRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	var err error
	if req.Mode == "emergency" {
		err = d.Pump.StopEmergency()
	} else {
		err = d.Pump.Stop()
	}
	if err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"stopped": true})
}

type concRequest struct {
	Value float64 `json:"value"`
}

func (d Deps) handleConcSample(w http.ResponseWriter, r *http.Request) {
	var req concRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"concentration": d.Concentrat.Sample(req.Value)})
}

func (d Deps) handleNipClose(w http.ResponseWriter, _ *http.Request) {
	if err := d.Nip.Close(); err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"closed": true})
}

type calTargetRequest struct {
	Delta float64 `json:"delta"`
}

func (d Deps) handleCalTarget(w http.ResponseWriter, r *http.Request) {
	var req calTargetRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"target": d.CalSection.Adjust(req.Delta)})
}

type stabilizeRequest struct {
	Speed float64 `json:"speed"`
}

func (d Deps) handleStabilize(w http.ResponseWriter, r *http.Request) {
	var req stabilizeRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	if err := d.ReelSpeed.Stabilize(req.Speed); err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"stable": true})
}

type engageRequest struct {
	Spool string `json:"spool"`
}

func (d Deps) handleEngage(w http.ResponseWriter, r *http.Request) {
	var req engageRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	if err := d.Spool.EngageNew(req.Spool); err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"spool": req.Spool})
}

func (d Deps) handleChange(w http.ResponseWriter, _ *http.Request) {
	if err := d.Transfer.Change(); err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"changed": true})
}

func (d Deps) handleRetry(w http.ResponseWriter, _ *http.Request) {
	if err := d.Transfer.Retry(); err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"retried": true})
}

func (d Deps) handleBreak(w http.ResponseWriter, _ *http.Request) {
	if err := d.Break.ReportBreak(); err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"reported": true})
}

func (d Deps) handleReelStop(w http.ResponseWriter, _ *http.Request) {
	if err := d.Stop.StopSheet(); err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"stopped": true})
}

func (d Deps) handlePickup(w http.ResponseWriter, _ *http.Request) {
	if err := d.Pickup.PickupDone(); err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"reset": true})
}

type alarmRequest struct {
	Action string  `json:"action"`
	Value  float64 `json:"value"`
}

func (d Deps) handleAlarm(w http.ResponseWriter, r *http.Request) {
	var req alarmRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	var err error
	if req.Action == "clear" {
		err = d.Alarm.Clear()
	} else {
		err = d.Alarm.RaiseConcentration(req.Value)
	}
	if err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"alarm": d.Alarm.ConcentrationAlarm()})
}

type tempTargetRequest struct {
	Value float64 `json:"value"`
}

func (d Deps) handleTempTarget(w http.ResponseWriter, r *http.Request) {
	var req tempTargetRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	if err := d.TempCtrl.SetTarget(req.Value); err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"target": req.Value})
}

type waterReadingRequest struct {
	Sensor string  `json:"sensor"`
	Value  float64 `json:"value"`
}

func (d Deps) handleWaterReading(w http.ResponseWriter, r *http.Request) {
	var req waterReadingRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	reading, err := d.Water.RecordReading(req.Sensor, req.Value)
	if err != nil {
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, reading)
}

func (d Deps) handleState(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, d.state())
}

func (d Deps) handleAudit(w http.ResponseWriter, r *http.Request) {
	section := r.URL.Query().Get("section")
	limit := d.Config.MaxHistory
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	writeJSON(w, http.StatusOK, d.Audit.List(section, limit))
}

type waterPayload struct {
	Readings []water.Reading `json:"readings"`
	Banner   water.Banner    `json:"banner"`
}

func (d Deps) handleWater(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, waterPayload{
		Readings: d.Water.Latest(),
		Banner:   d.Banner.Build(),
	})
}

type pressurePayload struct {
	Reading  steam.PressureReading `json:"reading"`
	Baseline float64               `json:"baseline"`
}

func (d Deps) handlePressure(w http.ResponseWriter, r *http.Request) {
	value := 4.0
	if raw := r.URL.Query().Get("value"); raw != "" {
		if parsed, err := strconv.ParseFloat(raw, 64); err == nil {
			value = parsed
		}
	}
	writeJSON(w, http.StatusOK, pressurePayload{
		Reading:  d.Pressure.Read(value),
		Baseline: d.Pressure.Baseline(),
	})
}
