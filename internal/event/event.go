package event

import "sync"

type Event struct {
	Topic   string
	Payload any
}

type Handler func(Event)

type Bus struct {
	mu   sync.RWMutex
	subs map[string][]Handler
}

func New() *Bus {
	return &Bus{subs: make(map[string][]Handler)}
}

func (b *Bus) Publish(topic string, payload any) {
	b.mu.RLock()
	handlers := make([]Handler, 0, len(b.subs[topic]))
	handlers = append(handlers, b.subs[topic]...)
	b.mu.RUnlock()
	for _, handler := range handlers {
		handler(Event{Topic: topic, Payload: payload})
	}
}

func (b *Bus) Subscribe(topic string, handler Handler) {
	b.mu.Lock()
	b.subs[topic] = append(b.subs[topic], handler)
	b.mu.Unlock()
}
