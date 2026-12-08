// El servicio simulator hace de flota: una vez por segundo avanza los vuelos.
package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/patricioarmesto/0011-zipline/internal/bus"
	"github.com/patricioarmesto/0011-zipline/internal/positions"
	"github.com/patricioarmesto/0011-zipline/internal/sim"
	"github.com/patricioarmesto/0011-zipline/internal/store"
)

func main() {
	st, err := store.Open(os.Getenv("POSTGRES_DSN"))
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	deps := sim.Deps{Store: st, Pub: bus.NewWriter(os.Getenv("KAFKA_BROKER")), Positions: positions.New(os.Getenv("REDIS_ADDR"))}
	log.Println("simulator: un tick por segundo")
	for now := range time.Tick(time.Second) {
		if err := sim.Tick(context.Background(), now, deps); err != nil {
			log.Printf("simulator: %v", err)
		}
	}
}
