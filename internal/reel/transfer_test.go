package reel_test

import (
	"testing"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/broke"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/reel"
	"papermill/zxy76/internal/store"
)

// setup wires a real SpoolService + TransferService (with a live TailService
// listening on the NewSpoolEngaged event), matching the production graph.
func setup(t *testing.T) (*reel.SpoolService, *reel.TransferService) {
	t.Helper()
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	bus := event.New()
	reg := ns.NewRegistry()
	au := audit.New(st)
	tail := broke.NewTailService(st, bus, reg, au)
	spool := reel.NewSpoolService(st, bus, reg, au)
	transfer := reel.NewTransferService(st, bus, reg, au, tail)
	return spool, transfer
}

// 换卷时序铁律：新卷轴未投入之前不允许退旧卷轴。
func TestChangeRejectsBeforeNewSpoolEngaged(t *testing.T) {
	_, transfer := setup(t)

	// 未投新卷轴即退旧卷轴，纸尾会失去支撑直接绷断，必须被拒绝。
	if err := transfer.Change(); err == nil {
		t.Fatal("expected change to fail before new spool engaged, got nil error")
	}
	if got := transfer.Seq(); got != 0 {
		t.Fatalf("expected seq=0 after rejected change, got %d", got)
	}
}

// 投新卷轴后，退旧卷轴应当成功。
func TestChangeSucceedsAfterNewSpoolEngaged(t *testing.T) {
	spool, transfer := setup(t)

	if err := spool.EngageNew("spool-1"); err != nil {
		t.Fatalf("engage: %v", err)
	}
	if err := transfer.Change(); err != nil {
		t.Fatalf("expected change to succeed after engaging new spool, got %v", err)
	}
	if got := transfer.Seq(); got != 1 {
		t.Fatalf("expected seq=1 after successful change, got %d", got)
	}
}

// 每次换卷都必须重新投新卷轴：就绪标志在换卷后被消费，不能跨卷复用。
func TestChangeRequiresReengagingBeforeNextChange(t *testing.T) {
	spool, transfer := setup(t)

	// 第一次换卷：先投新卷轴再换，成功。
	if err := spool.EngageNew("spool-1"); err != nil {
		t.Fatalf("engage #1: %v", err)
	}
	if err := transfer.Change(); err != nil {
		t.Fatalf("change #1: %v", err)
	}

	// 第二次换卷未重新投新卷轴，必须被拒绝。
	if err := transfer.Change(); err == nil {
		t.Fatal("expected second change to fail without re-engaging new spool, got nil error")
	}
	if got := transfer.Seq(); got != 1 {
		t.Fatalf("expected seq to remain 1 after rejected change, got %d", got)
	}

	// 重新投新卷轴后，第二次换卷应当成功。
	if err := spool.EngageNew("spool-2"); err != nil {
		t.Fatalf("engage #2: %v", err)
	}
	if err := transfer.Change(); err != nil {
		t.Fatalf("expected second change to succeed after re-engaging new spool, got %v", err)
	}
	if got := transfer.Seq(); got != 2 {
		t.Fatalf("expected seq=2 after second successful change, got %d", got)
	}
}

// 换卷重试同样受时序约束：未投新卷轴不允许重试退旧卷轴。
func TestRetryAlsoRequiresNewSpoolEngaged(t *testing.T) {
	spool, transfer := setup(t)

	if err := transfer.Retry(); err == nil {
		t.Fatal("expected retry to fail before new spool engaged, got nil error")
	}
	if err := spool.EngageNew("spool-1"); err != nil {
		t.Fatalf("engage: %v", err)
	}
	if err := transfer.Retry(); err != nil {
		t.Fatalf("expected retry to succeed after engaging new spool, got %v", err)
	}
}
