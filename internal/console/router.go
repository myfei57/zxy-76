package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/broke"
	"papermill/zxy76/internal/cal"
	"papermill/zxy76/internal/config"
	"papermill/zxy76/internal/dry"
	"papermill/zxy76/internal/glue"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/press"
	"papermill/zxy76/internal/reel"
	"papermill/zxy76/internal/steam"
	"papermill/zxy76/internal/store"
	"papermill/zxy76/internal/temp"
	"papermill/zxy76/internal/water"
)

type Deps struct {
	Config     config.Config
	Registry   *ns.Registry
	Store      *store.Store
	Audit      *audit.Service
	Press      *press.Dewaterer
	DrySpeed   *dry.SpeedControl
	Drum       *dry.DrumController
	Sheet      *dry.SheetGuard
	Profile    *dry.ProfileService
	Curve      *dry.DryingCurve
	Section    *dry.SectionService
	Trap       *steam.TrapService
	Valve      *steam.ValveService
	Gain       *steam.GainService
	Close      *steam.CloseService
	Pressure   *steam.PressureService
	Roll       *glue.RollService
	Pump       *glue.PumpService
	Concentrat *glue.ConcentrationService
	Nip        *cal.NipService
	CalSection *cal.Section
	Spool      *reel.SpoolService
	ReelSpeed  *reel.SpeedService
	Transfer   *reel.TransferService
	Break      *reel.BreakService
	Stop       *reel.StopService
	Tail       *broke.TailService
	Pickup     *broke.PickupService
	Sensors    *temp.SensorService
	Alarm      *temp.AlarmService
	TempCtrl   *temp.ControlService
	Water      *water.MoistureService
	Banner     *water.BannerProfile
}

func NewRouter(deps Deps) http.Handler {
	router := chi.NewRouter()
	router.Post("/api/press/dewater", deps.handleDewater)
	router.Post("/api/dry/speed", deps.handleSpeedUp)
	router.Post("/api/dry/configure", deps.handleConfigure)
	router.Post("/api/steam/drain", deps.handleDrain)
	router.Post("/api/steam/valve", deps.handleValve)
	router.Post("/api/steam/recalibrate", deps.handleRecalibrate)
	router.Post("/api/steam/close", deps.handleSteamClose)
	router.Post("/api/glue/lift", deps.handleLift)
	router.Post("/api/glue/stop", deps.handlePumpStop)
	router.Post("/api/glue/conc", deps.handleConcSample)
	router.Post("/api/cal/nip", deps.handleNipClose)
	router.Post("/api/cal/target", deps.handleCalTarget)
	router.Post("/api/reel/stabilize", deps.handleStabilize)
	router.Post("/api/reel/engage", deps.handleEngage)
	router.Post("/api/reel/change", deps.handleChange)
	router.Post("/api/reel/retry", deps.handleRetry)
	router.Post("/api/reel/break", deps.handleBreak)
	router.Post("/api/reel/stop", deps.handleReelStop)
	router.Post("/api/broke/reset", deps.handlePickup)
	router.Post("/api/temp/alarm", deps.handleAlarm)
	router.Post("/api/temp/target", deps.handleTempTarget)
	router.Post("/api/water/reading", deps.handleWaterReading)
	router.Get("/api/state", deps.handleState)
	router.Get("/api/audit", deps.handleAudit)
	router.Get("/api/water", deps.handleWater)
	router.Get("/api/pressure", deps.handlePressure)
	router.Handle("/*", staticHandler(deps.Config.StaticDir))
	return router
}
