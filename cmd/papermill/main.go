package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/broke"
	"papermill/zxy76/internal/cal"
	"papermill/zxy76/internal/config"
	"papermill/zxy76/internal/console"
	"papermill/zxy76/internal/dry"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/glue"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/press"
	"papermill/zxy76/internal/reel"
	"papermill/zxy76/internal/steam"
	"papermill/zxy76/internal/store"
	"papermill/zxy76/internal/temp"
	"papermill/zxy76/internal/water"
)

func main() {
	cfg, err := config.FromEnv()
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.New(cfg.DataDir)
	if err != nil {
		log.Fatal(err)
	}
	bus := event.New()
	reg := ns.NewRegistry()
	registerSections(reg)
	au := audit.New(st)
	if err := au.Restore(); err != nil {
		log.Fatal(err)
	}

	pressSvc := press.New(st, bus, reg, au)
	drySpeed := dry.NewSpeedControl(st, bus, reg, au)
	drum := dry.NewDrumController(st, bus, reg, au)
	sheet := dry.NewSheetGuard(st, bus, reg, au)
	profile := dry.NewProfileService(st, bus, reg, au)
	curve := dry.NewDryingCurve(st, bus, reg, au)
	section := dry.NewSectionService(st, bus, reg, au, cfg.DrySections)
	trap := steam.NewTrapService(st, bus, reg, au)
	valve := steam.NewValveService(st, bus, reg, au, drum)
	gain := steam.NewGainService(st, bus, reg, au)
	steamClose := steam.NewCloseService(st, bus, reg, au)
	pressure := steam.NewPressureService(st, reg, au)
	roll := glue.NewRollService(st, bus, reg, au)
	pump := glue.NewPumpService(st, bus, reg, au, sheet)
	conc := glue.NewConcentrationService(st, reg, au)
	nip := cal.NewNipService(st, bus, reg, au)
	calSection := cal.NewSection(35)
	spool := reel.NewSpoolService(st, bus, reg, au)
	reelSpeed := reel.NewSpeedService(st, bus, reg, au)
	tail := broke.NewTailService(st, bus, reg, au)
	transfer := reel.NewTransferService(st, bus, reg, au, tail)
	breakSvc := reel.NewBreakService(st, bus, reg, au)
	stopSvc := reel.NewStopService(st, bus, reg, au)
	pickup := broke.NewPickupService(st, bus, reg, au)
	sensors := temp.NewSensorService(st, bus, reg, au)
	alarm := temp.NewAlarmService(st, bus, reg, au)
	tempCtrl := temp.NewControlService(st, reg, au)
	waterSvc := water.NewMoistureService(st, reg, au)
	banner := water.NewBannerProfile(reg, waterSvc)

	_ = pressSvc.Restart()
	_ = drySpeed.Restart()
	if _, err := drySpeed.ResumeSpeed(); err != nil {
		log.Fatal(err)
	}
	_ = drum.Restart()
	_ = sheet.Restart()
	_ = profile.Restart()
	_ = curve.Restart()
	_ = section.Restart()
	_ = trap.Restart()
	_ = valve.Restart()
	_ = gain.Restart()
	_ = steamClose.Restart()
	_ = roll.Restart()
	_ = pump.Restart()
	_ = nip.Restart()
	_ = spool.Restart()
	_ = reelSpeed.Restart()
	_ = transfer.Restart()
	_ = breakSvc.Restart()
	_ = stopSvc.Restart()
	_ = tail.Restart()
	_ = pickup.Restart()
	_ = sensors.Restart()
	_ = alarm.Restart()
	_ = tempCtrl.Restart()
	_ = waterSvc.Restart()

	if err := section.Configure(cfg.DrySections); err != nil {
		log.Fatal(err)
	}

	deps := console.Deps{
		Config:     cfg,
		Registry:   reg,
		Store:      st,
		Audit:      au,
		Press:      pressSvc,
		DrySpeed:   drySpeed,
		Drum:       drum,
		Sheet:      sheet,
		Profile:    profile,
		Curve:      curve,
		Section:    section,
		Trap:       trap,
		Valve:      valve,
		Gain:       gain,
		Close:      steamClose,
		Pressure:   pressure,
		Roll:       roll,
		Pump:       pump,
		Concentrat: conc,
		Nip:        nip,
		CalSection: calSection,
		Spool:      spool,
		ReelSpeed:  reelSpeed,
		Transfer:   transfer,
		Break:      breakSvc,
		Stop:       stopSvc,
		Tail:       tail,
		Pickup:     pickup,
		Sensors:    sensors,
		Alarm:      alarm,
		TempCtrl:   tempCtrl,
		Water:      waterSvc,
		Banner:     banner,
	}

	handler := console.NewRouter(deps)
	server := &http.Server{Addr: cfg.Listen, Handler: handler}
	go func() {
		log.Printf("papermill listening on %s", cfg.Listen)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
}

func registerSections(reg *ns.Registry) {
	reg.Register(ns.Section{ID: "press", Name: "压榨部", Zone: 1})
	reg.Register(ns.Section{ID: "dry", Name: "干燥部", Zone: 2})
	reg.Register(ns.Section{ID: "steam", Name: "蒸汽部", Zone: 2})
	reg.Register(ns.Section{ID: "glue", Name: "施胶部", Zone: 3})
	reg.Register(ns.Section{ID: "cal", Name: "压光机", Zone: 4})
	reg.Register(ns.Section{ID: "reel", Name: "卷取部", Zone: 5})
	reg.Register(ns.Section{ID: "broke", Name: "损纸部", Zone: 5})
	reg.Register(ns.Section{ID: "temp", Name: "温度控制", Zone: 2})
	reg.Register(ns.Section{ID: "water", Name: "水份测量", Zone: 3})
}
