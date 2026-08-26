package cal

import (
	"errors"

	"papermill/zxy76/internal/audit"
	"papermill/zxy76/internal/event"
	"papermill/zxy76/internal/ns"
	"papermill/zxy76/internal/store"
)

type NipService struct {
	store  *store.Store
	bus    *event.Bus
	reg    *ns.Registry
	audit  *audit.Service
	stable bool
	closed bool
}

func NewNipService(st *store.Store, bus *event.Bus, reg *ns.Registry, au *audit.Service) *NipService {
	n := &NipService{store: st, bus: bus, reg: reg, audit: au}
	// 速度稳定前不允许合压区：低速下重压会在纸面压出亮道，导致整卷光泽不均。
	// 卷取部稳速后发布 SpeedStable 事件，此处据之置位才放行合压。
	// stable 只作运行期锁存，不落盘：每次启动重新要求一次稳速确认，
	// 与 reel.SpeedService 不在 Restart 中恢复 stable 的语义一致，避免重启后用过期标志放行合压。
	bus.Subscribe(event.SpeedStable, func(_ event.Event) {
		n.stable = true
	})
	return n
}

func (n *NipService) Close() error {
	if !n.stable {
		return errors.New("line speed not stable")
	}
	if err := n.store.SaveBool("cal.nip.closed", true); err != nil {
		return err
	}
	n.closed = true
	n.reg.SetState("cal", "nip_closed")
	n.audit.Record("cal", "nip_close", "speed stable")
	n.bus.Publish(event.NipClosed, true)
	return nil
}

func (n *NipService) Restart() error {
	closed, ok, err := n.store.LoadBool("cal.nip.closed")
	if err != nil {
		return err
	}
	if ok {
		n.closed = closed
	}
	// stable 不从持久层恢复：启动后需等待新一轮 SpeedStable 事件再置位。
	return nil
}

func (n *NipService) Closed() bool {
	return n.closed
}

func (n *NipService) Stable() bool {
	return n.stable
}
