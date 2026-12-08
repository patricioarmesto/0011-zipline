// Package realtime reparte la telemetría entre los WebSockets abiertos
// (fan-out): Kafka se lee una sola vez, haya uno o cien mirando.
package realtime

import "sync"

type Hub struct {
	mu   sync.Mutex
	subs map[string]map[chan []byte]struct{} // delivery_id → suscriptores
}

func NewHub() *Hub { return &Hub{subs: map[string]map[chan []byte]struct{}{}} }

func (h *Hub) Subscribe(deliveryID string) (<-chan []byte, func()) {
	ch := make(chan []byte, 8)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[deliveryID] == nil {
		h.subs[deliveryID] = map[chan []byte]struct{}{}
	}
	h.subs[deliveryID][ch] = struct{}{}
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.subs[deliveryID], ch)
		if len(h.subs[deliveryID]) == 0 {
			delete(h.subs, deliveryID)
		}
	}
}

// Publish nunca espera: a un cliente lento se le descartan muestras. Una
// posición vieja no vale la pena si atrasa a todos los demás.
func (h *Hub) Publish(deliveryID string, msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[deliveryID] {
		select {
		case ch <- msg:
		default:
		}
	}
}
