package reel

import (
	"fmt"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/broke"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type TransferService struct {
	store *store.Store
	bus   *event.Bus
	reg   *ns.Registry
	audit *audit.Service
	tail  *broke.TailService
	seq   int
}

func NewTransferService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service, tail *broke.TailService) *TransferService {
	return &TransferService{store: st, bus: bus, reg: reg, audit: au, tail: tail}
}

func (t *TransferService) Change() error {
	return t.change(false)
}

func (t *TransferService) Retry() error {
	return t.change(true)
}

func (t *TransferService) change(retry bool) error {
	// 新卷轴未投入之前不允许退旧卷轴，否则纸尾失去支撑会直接绷断。
	// 投新卷轴时 TailService 会置位就绪标志，此处据此校验换卷时序。
	if t.tail == nil || !t.tail.Ready() {
		return fmt.Errorf("new spool not engaged: engage new spool before retracting the old spool")
	}
	t.tail.MarkConsumed()
	t.seq++
	if err := t.store.SaveBool("reel.spool.old_retracted", true); err != nil {
		return err
	}
	action := "reel_change"
	if retry {
		action = "reel_change_retry"
	}
	t.reg.SetState("reel", "old_retracted")
	t.audit.Record("reel", action, fmt.Sprintf("seq=%d old spool retracted (new spool engaged)", t.seq))
	t.bus.Publish(event.OldRetracted, retry)
	return nil
}

func (t *TransferService) Restart() error {
	return nil
}

func (t *TransferService) Seq() int {
	return t.seq
}
