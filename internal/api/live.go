package api

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

type Positions interface {
	Get(ctx context.Context, droneID string) ([]byte, error)
}

// position le da al mapa el último punto al abrirse, sin tocar Postgres ni
// esperar el próximo mensaje del WebSocket.
func (a *API) position(w http.ResponseWriter, r *http.Request) {
	b, err := a.Positions.Get(r.Context(), r.PathValue("id"))
	switch {
	case err != nil:
		log.Printf("api: redis: %v", err)
		fail(w, 500, "no pude leer la posición")
	case b == nil:
		fail(w, 404, "sin posición reciente")
	default:
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	}
}

// ws empuja la telemetría de una entrega. Es de una sola dirección: el cliente
// no manda nada.
func (a *API) ws(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("delivery_id")
	if id == "" {
		fail(w, 400, "falta delivery_id")
		return
	}
	// Suscribirse antes de aceptar: no se pierde nada entre el handshake y el
	// primer envío.
	msgs, cancel := a.Hub.Subscribe(id)
	defer cancel()
	c, err := websocket.Accept(w, r, nil) // rechaza orígenes de otro host
	if err != nil {
		return
	}
	defer c.CloseNow()
	ctx := c.CloseRead(r.Context())
	for {
		select {
		case <-ctx.Done():
			return
		case m := <-msgs:
			wctx, done := context.WithTimeout(ctx, 5*time.Second)
			err := c.Write(wctx, websocket.MessageText, m)
			done()
			if err != nil {
				return
			}
		}
	}
}
