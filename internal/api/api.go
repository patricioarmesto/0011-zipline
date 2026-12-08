// Package api es la puerta HTTP de las entregas.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/patricioarmesto/0011-zipline/internal/domain"
	"github.com/patricioarmesto/0011-zipline/internal/realtime"
	"github.com/patricioarmesto/0011-zipline/internal/store"
)

// Las interfaces las define quien las usa: así los tests corren sin Postgres ni
// Kafka.
type Store interface {
	Create(context.Context, domain.NewDelivery) (domain.Delivery, error)
	List(context.Context) ([]domain.Delivery, error)
	Dispatch(ctx context.Context, id string) (domain.Delivery, error)
}

type Publisher interface {
	Publish(ctx context.Context, topic, key string, v any) error
}

type API struct {
	store Store
	pub   Publisher
	// Lo necesario para el mapa en vivo; lo completa main.
	Positions Positions
	Hub       *realtime.Hub
}

func New(s Store, p Publisher) *API { return &API{store: s, pub: p} }

func (a *API) Routes() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	m.HandleFunc("GET /hubs", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, domain.Hubs) })
	m.HandleFunc("POST /deliveries", a.create)
	m.HandleFunc("GET /deliveries", a.list)
	m.HandleFunc("POST /deliveries/{id}/dispatch", a.dispatch)
	m.HandleFunc("GET /drones/{id}/position", a.position)
	m.HandleFunc("GET /ws", a.ws)
	return m
}

// create guarda la entrega en queued y responde. NO busca un dron acá, y es a
// propósito:
//   - puede no haber ninguno libre, y el pedido no es inválido por eso: tiene
//     que esperar. Un request HTTP no puede quedarse colgado minutos.
//   - dos requests simultáneos competirían por el mismo dron; con un solo
//     asignador hay un único lugar donde decidir.
//   - si la asignación falla, la entrega ya está guardada y se reintenta sola.
func (a *API) create(w http.ResponseWriter, r *http.Request) {
	var n domain.NewDelivery
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&n); err != nil {
		fail(w, 400, "el body no es JSON válido")
		return
	}
	if err := n.Validate(); err != nil {
		fail(w, 400, err.Error())
		return
	}
	d, err := a.store.Create(r.Context(), n)
	if err != nil {
		log.Printf("api: no pude crear la entrega: %v", err)
		fail(w, 500, "no pude crear la entrega")
		return
	}
	a.publish(d)
	writeJSON(w, 201, d)
}

// publish avisa el cambio de estado. La entrega ya está en Postgres, así que un
// Kafka caído no es un error para el cliente: se loguea y los reportes quedan
// atrasados. Garantizar las dos escrituras juntas es Transactional Outbox,
// fuera de alcance a propósito.
func (a *API) publish(d domain.Delivery) {
	// Contexto propio: si el cliente corta, el evento igual tiene que salir.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := a.pub.Publish(ctx, domain.TopicDeliveries, d.ID, domain.EventFor(d)); err != nil {
		log.Printf("api: no pude publicar %s de %s: %v", d.Status, d.ID, err)
	}
}

func (a *API) list(w http.ResponseWriter, r *http.Request) {
	ds, err := a.store.List(r.Context())
	if err != nil {
		log.Printf("api: no pude listar: %v", err)
		fail(w, 500, "no pude listar las entregas")
		return
	}
	writeJSON(w, 200, ds)
}

// dispatch solo cambia el estado. El vuelo lo levanta el simulador, que mira qué
// hay en flying: la API no necesita saber dónde corre ni llamarlo.
func (a *API) dispatch(w http.ResponseWriter, r *http.Request) {
	d, err := a.store.Dispatch(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, store.ErrNotFound):
		fail(w, 404, err.Error())
	case errors.Is(err, store.ErrConflict):
		fail(w, 409, err.Error())
	case err != nil:
		log.Printf("api: no pude despachar: %v", err)
		fail(w, 500, "no pude despachar la entrega")
	default:
		a.publish(d)
		writeJSON(w, 200, d)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
