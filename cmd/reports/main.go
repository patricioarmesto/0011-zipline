// El servicio reports consume los eventos, los copia a ClickHouse y sirve las
// consultas del dashboard.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/patricioarmesto/0011-zipline/internal/bus"
	"github.com/patricioarmesto/0011-zipline/internal/domain"
	"github.com/patricioarmesto/0011-zipline/internal/report"
)

func main() {
	ctx := context.Background()
	broker := os.Getenv("KAFKA_BROKER")
	ch := &report.ClickHouse{URL: os.Getenv("CLICKHOUSE_URL"), User: os.Getenv("CLICKHOUSE_USER"), Password: os.Getenv("CLICKHOUSE_PASSWORD")}

	go report.Consume(ctx, bus.NewReader(broker, "reports-deliveries", domain.TopicDeliveries), ch)
	go countTelemetry(ctx, broker)

	mux := http.NewServeMux()
	mux.Handle("GET /api/stats", ch.Stats())
	mux.HandleFunc("GET /health", func(http.ResponseWriter, *http.Request) {})
	srv := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Println("reports escuchando en :8080")
	log.Fatal(srv.ListenAndServe())
}

// countTelemetry lee la telemetría con su propio grupo, sin afectar al mapa.
// deliveries_report no tiene dónde guardar posiciones, así que acá solo se
// cuenta: es el enchufe donde iría una tabla de trayectorias.
func countTelemetry(ctx context.Context, broker string) {
	r := bus.NewReader(broker, "reports-telemetry", domain.TopicTelemetry)
	for n := 1; ; n++ {
		// ReadMessage confirma solo: perder la cuenta no importa.
		if _, err := r.ReadMessage(ctx); err != nil {
			log.Printf("reports: telemetría: %v", err)
			time.Sleep(time.Second)
			continue
		}
		if n%100 == 0 {
			log.Printf("reports: %d muestras de telemetría leídas", n)
		}
	}
}
