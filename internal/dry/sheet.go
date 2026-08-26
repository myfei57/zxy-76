package dry

import (
	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type SheetGuard struct {
	store  *store.Store
	bus    *event.Bus
	reg    *ns.Registry
	audit  *audit.Service
	lifted bool
}

func NewSheetGuard(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *SheetGuard {
	guard := &SheetGuard{store: st, bus: bus, reg: reg, audit: au}
	// 施胶辊未抬起前禁止停胶泵：辊缝里的残胶会在泵停后滴到纸面留下一串胶斑。
	// 跟踪 RollLifted 事件，使 LiftOK() 真正反映施胶辊是否已抬起。
	bus.Subscribe(event.RollLifted, func(_ event.Event) {
		guard.lifted = true
	})
	return guard
}

// LiftOK 报告施胶辊是否已抬起。胶泵只有在它返回 true 后才允许停止，
// 这样辊缝已张开，残胶不会滴到纸面上。
func (g *SheetGuard) LiftOK() bool {
	return g.lifted
}

func (g *SheetGuard) Restart() error {
	lifted, ok, err := g.store.LoadBool("glue.roll.lifted")
	if err != nil {
		return err
	}
	if ok {
		g.lifted = lifted
	}
	return nil
}