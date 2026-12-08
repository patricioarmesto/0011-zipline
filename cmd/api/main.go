// El servicio api atiende HTTP: crea, lista y despacha entregas, y empuja la telemetría
// por WebSocket.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/patricioarmesto/0011-zipline/internal/api"
	"github.com/patricioarmesto/0011-zipline/internal/bus"
	"github.com/patricioarmesto/0011-zipline/internal/domain"
	"github.com/patricioarmesto/0011-zipline/internal/positions"
	"github.com/patricioarmesto/0011-zipline/internal/realtime"
	"github.com/patricioarmesto/0011-zipline/internal/store"
)

func main() {
	st, err := store.Open(os.Getenv("POSTGRES_DSN"))
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	broker := os.Getenv("KAFKA_BROKER")
	a := api.New(st, bus.NewWriter(broker))
	a.Positions = positions.New(os.Getenv("REDIS_ADDR"))
	a.Hub = realtime.NewHub()
	// La clave del mensaje es el delivery_id: alcanza para repartir sin abrirlo.
	go bus.Tail(context.Background(), broker, domain.TopicTelemetry, a.Hub.Publish)
	srv := &http.Server{Addr: ":8080", Handler: a.Routes(), ReadHeaderTimeout: 5 * time.Second}
	log.Println("api escuchando en :8080")
	log.Fatal(srv.ListenAndServe())
}
