// El servicio api atiende HTTP: crea y lista entregas.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/patricioarmesto/0011-zipline/internal/api"
	"github.com/patricioarmesto/0011-zipline/internal/bus"
	"github.com/patricioarmesto/0011-zipline/internal/store"
)

func main() {
	st, err := store.Open(os.Getenv("POSTGRES_DSN"))
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	a := api.New(st, bus.NewWriter(os.Getenv("KAFKA_BROKER")))
	srv := &http.Server{Addr: ":8080", Handler: a.Routes(), ReadHeaderTimeout: 5 * time.Second}
	log.Println("api escuchando en :8080")
	log.Fatal(srv.ListenAndServe())
}
