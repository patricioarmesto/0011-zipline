// Package sim mueve los drones: una vez por segundo calcula dónde está cada uno.
//
// ¿Por qué la telemetría va por Kafka y no a Postgres? Es un chorro continuo (un
// dato por dron por segundo) que nadie actualiza ni consulta por id: se lee en
// orden y varios lo quieren a la vez. Eso es un log, no una tabla. En Postgres
// serían escrituras sin parar compitiendo con lo que sí importa: el estado de
// las entregas. Ver ADR-002.
//
// ¿Por qué la posición actual va en Redis? Para dibujar el mapa solo importa el
// último punto. SET pisa el anterior, se lee en microsegundos y el TTL borra
// solo los drones que dejaron de reportar.
package sim

import (
	"context"
	"log"
	"time"

	"github.com/patricioarmesto/0011-zipline/internal/domain"
	"github.com/patricioarmesto/0011-zipline/internal/flight"
	"github.com/patricioarmesto/0011-zipline/internal/store"
)

type Store interface {
	Flying(context.Context) ([]store.Flight, error)
	Finish(ctx context.Context, id, status, droneStatus string, battery int) (domain.Delivery, bool, error)
}

type Publisher interface {
	Publish(ctx context.Context, topic, key string, v any) error
}

type Positions interface {
	Set(context.Context, domain.Telemetry) error
}

type Deps struct {
	Store     Store
	Pub       Publisher
	Positions Positions
}

// Tick procesa todos los vuelos en el instante `now`. No guarda nada entre
// llamadas: si el proceso se reinicia, los vuelos siguen donde corresponde.
func Tick(ctx context.Context, now time.Time, deps Deps) error {
	flights, err := deps.Store.Flying(ctx)
	if err != nil {
		return err
	}
	for _, f := range flights {
		step(ctx, now, deps, f)
	}
	return nil
}

func step(parent context.Context, now time.Time, deps Deps, f store.Flight) {
	// La telemetría tiene su propio plazo: si Kafka está colgado y lo agota,
	// todavía queda tiempo para cerrar el vuelo en Postgres.
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	d := f.Delivery
	s := flight.Evaluate(f.From, flight.Point{Lat: d.DestLat, Lng: d.DestLng}, *d.BatteryAtTakeoff, now.Sub(*d.TookOffAt))

	t := domain.Telemetry{DeliveryID: d.ID, DroneID: *d.DroneID, Lat: s.Pos.Lat, Lng: s.Pos.Lng, Battery: s.Battery}
	if s.Outcome == flight.InFlight {
		t.Speed = flight.Speed
	}
	// Una muestra perdida no es grave: en un segundo llega otra. Por eso un
	// error acá se loguea y el vuelo sigue.
	if err := deps.Positions.Set(ctx, t); err != nil {
		log.Printf("simulator: redis: %v", err)
	}
	if err := deps.Pub.Publish(ctx, domain.TopicTelemetry, d.ID, t); err != nil {
		log.Printf("simulator: kafka: %v", err)
	}

	status, drone := domain.Failed, "maintenance"
	switch s.Outcome {
	case flight.InFlight:
		return
	case flight.Arrived:
		// Sin vuelo de regreso: el dron se considera de vuelta en su hub.
		status, drone = domain.Delivered, "available"
	case flight.OutOfBounds:
		log.Printf("simulator: GEOFENCE: %s (%s) fuera de CABA en %.5f,%.5f", d.ID, *d.DroneID, t.Lat, t.Lng)
	case flight.OutOfBattery:
		log.Printf("simulator: %s (%s) sin batería antes de llegar", d.ID, *d.DroneID)
	}
	ctx, cancelFinish := context.WithTimeout(parent, 5*time.Second)
	defer cancelFinish()
	done, ok, err := deps.Store.Finish(ctx, d.ID, status, drone, s.Battery)
	if err != nil {
		log.Printf("simulator: no pude cerrar %s, reintento en el próximo tick: %v", d.ID, err)
		return
	}
	if ok {
		if err := deps.Pub.Publish(ctx, domain.TopicDeliveries, d.ID, domain.EventFor(done)); err != nil {
			log.Printf("simulator: kafka: %v", err)
		}
	}
}
