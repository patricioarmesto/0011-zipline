// El servicio assigner junta entregas en queued con drones disponibles.
//
// ¿Por qué un worker y no el request? Asignar depende de algo que el cliente no
// controla: que haya un dron libre y cargado. Un proceso aparte puede esperar y
// reintentar sin que nadie quede con una conexión abierta, y al ser uno solo es
// el único lugar que decide quién vuela.
//
// ¿Por qué cada 5 s por polling y no reaccionando al evento? Lo que destraba una
// entrega suele ser que un dron vuelva o se cargue, no que llegue otro pedido.
// Preguntarle a Postgres cubre todos los casos, incluso si se perdió un evento.
package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/patricioarmesto/0011-zipline/internal/bus"
	"github.com/patricioarmesto/0011-zipline/internal/domain"
	"github.com/patricioarmesto/0011-zipline/internal/store"
)

func main() {
	st, err := store.Open(os.Getenv("POSTGRES_DSN"))
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	pub := bus.NewWriter(os.Getenv("KAFKA_BROKER"))
	ctx := context.Background()
	log.Println("assigner: reviso cada 5s")

	for range time.Tick(5 * time.Second) {
		if err := st.Recharge(ctx); err != nil {
			log.Printf("assigner: no pude recargar: %v", err)
		}
		assigned, err := st.AssignAll(ctx)
		if err != nil {
			log.Printf("assigner: %v", err)
		}
		// Aunque haya fallado a mitad de camino, lo ya confirmado se anuncia.
		for _, d := range assigned {
			log.Printf("assigner: %s → %s", d.ID, *d.DroneID)
			if err := pub.Publish(ctx, domain.TopicDeliveries, d.ID, domain.EventFor(d)); err != nil {
				log.Printf("assigner: no pude publicar %s: %v", d.ID, err)
			}
		}
	}
}
