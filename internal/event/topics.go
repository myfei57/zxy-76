package event

const (
	DewaterPersisted      = "press.dewater.persisted"
	CondensateDrained     = "steam.condensate.drained"
	RollLifted            = "glue.roll.lifted"
	SpeedStable           = "reel.speed.stable"
	NewSpoolEngaged       = "reel.spool.engaged"
	BrokeHandled          = "broke.handled"
	ConcentrationAlarm    = "temp.alarm.concentration"
	AlarmCleared          = "temp.alarm.cleared"
	GainRecalibrated      = "steam.gain.recalibrated"
	SensorMapUpdated      = "temp.sensor.map.updated"
	SheetStopped          = "reel.sheet.stopped"
	SectionReconfigured   = "dry.section.reconfigured"
	SpeedRaised           = "dry.speed.raised"
	ValveOpened           = "steam.valve.opened"
	SteamClosed           = "steam.valve.closed"
	PumpStopped           = "glue.pump.stopped"
	NipClosed             = "cal.nip.closed"
	OldRetracted          = "reel.spool.old_retracted"
	BreakReported         = "reel.break.reported"
	TailReady             = "broke.tail.ready"
)
