package reel

import (
	"errors"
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
	if !t.tail.Ready() {
		return errors.New("new spool not engaged")
	}
	t.seq++
	if err := t.store.SaveFloat("reel.transfer.seq", float64(t.seq)); err != nil {
		return err
	}
	if err := t.store.SaveBool("reel.spool.old_retracted", true); err != nil {
		return err
	}
	action := "reel_change"
	if retry {
		action = "reel_change_retry"
	}
	t.reg.SetState("reel", "old_retracted")
	t.audit.Record("reel", action, fmt.Sprintf("seq=%d new spool engaged", t.seq))
	t.bus.Publish(event.OldRetracted, retry)
	return nil
}

func (t *TransferService) Restart() error {
	seq, ok, err := t.store.LoadFloat("reel.transfer.seq")
	if err != nil {
		return err
	}
	if ok {
		t.seq = int(seq)
	}
	return nil
}

func (t *TransferService) Seq() int {
	return t.seq
}
