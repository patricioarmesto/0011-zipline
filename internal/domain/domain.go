// Package domain tiene los tipos que comparten los cuatro servicios.
//
// ¿Por qué un paquete aparte? Los servicios no se llaman entre sí: lo único que
// comparten es la forma de los datos que viajan por Postgres y Kafka. Ese
// contrato vive en un solo lugar.
package domain

import (
	"errors"
	"time"
)

// Estados de una entrega. Solo avanzan: queued → assigned → flying → delivered
// o failed. Los reportes se apoyan en ese orden.
const (
	Queued    = "queued"
	Assigned  = "assigned"
	Flying    = "flying"
	Delivered = "delivered"
	Failed    = "failed"
)

const (
	TopicDeliveries = "deliveries.events"
	TopicTelemetry  = "telemetry.events"
)

// MaxWeightKg es la carga útil del dron: más que esto no despega.
const MaxWeightKg = 2.0

type Hub struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
}

// Hubs fijos: son infraestructura física, no cambian en la demo, así que no
// justifican una tabla. El seed de db/postgres/init.sql usa estas coordenadas.
var Hubs = []Hub{
	{"hub-norte", "Hub Norte", -34.5600, -58.4600},
	{"hub-centro", "Hub Centro", -34.6037, -58.3816},
	{"hub-sur", "Hub Sur", -34.6600, -58.4300},
}

func HubByID(id string) (Hub, bool) {
	for _, h := range Hubs {
		if h.ID == id {
			return h, true
		}
	}
	return Hub{}, false
}

// NewDelivery es el body de POST /deliveries. Los números son punteros para
// distinguir "no vino" de "vino en 0": sin eso, un body sin destino crearía una
// entrega al medio del Atlántico.
type NewDelivery struct {
	HubID    string   `json:"hub_id"`
	DestLat  *float64 `json:"dest_lat"`
	DestLng  *float64 `json:"dest_lng"`
	WeightKg *float64 `json:"weight_kg"`
}

func (n NewDelivery) Validate() error {
	// Sin hub_id la entrega es "automática": el asignador elige.
	if _, ok := HubByID(n.HubID); n.HubID != "" && !ok {
		return errors.New("hub_id desconocido")
	}
	if n.WeightKg == nil || *n.WeightKg <= 0 || *n.WeightKg > MaxWeightKg {
		return errors.New("weight_kg tiene que ser mayor a 0 y menor o igual a 2")
	}
	// Un destino fuera de CABA es válido acá a propósito: el que lo frena es el
	// geofencing, en vuelo.
	if n.DestLat == nil || *n.DestLat < -90 || *n.DestLat > 90 {
		return errors.New("dest_lat tiene que estar entre -90 y 90")
	}
	if n.DestLng == nil || *n.DestLng < -180 || *n.DestLng > 180 {
		return errors.New("dest_lng tiene que estar entre -180 y 180")
	}
	// Aceptar algo que ningún dron puede cubrir sería dejarlo en cola para siempre.
	if len(Candidates(n.HubID, *n.DestLat, *n.DestLng)) == 0 {
		return errors.New("el destino está fuera de la autonomía de los drones")
	}
	return nil
}

type Delivery struct {
	ID               string     `json:"id"`
	HubID            string     `json:"hub_id"`
	DestLat          float64    `json:"dest_lat"`
	DestLng          float64    `json:"dest_lng"`
	WeightKg         float64    `json:"weight_kg"`
	DroneID          *string    `json:"drone_id"`
	Status           string     `json:"status"`
	BatteryAtTakeoff *int       `json:"battery_at_takeoff"`
	CreatedAt        time.Time  `json:"created_at"`
	TookOffAt        *time.Time `json:"took_off_at"`
}

// DeliveryEvent es lo que viaja por deliveries.events en cada cambio de estado.
type DeliveryEvent struct {
	DeliveryID string    `json:"delivery_id"`
	HubID      string    `json:"hub_id"`
	DroneID    string    `json:"drone_id"`
	Status     string    `json:"status"`
	WeightKg   float64   `json:"weight_kg"`
	CreatedAt  time.Time `json:"created_at"`
	OccurredAt time.Time `json:"occurred_at"`
}

// EventFor arma el evento con el estado actual de la entrega. Lleva todo lo que
// necesita el que lee: reportes no tiene que ir a preguntarle nada a Postgres.
func EventFor(d Delivery) DeliveryEvent {
	e := DeliveryEvent{
		DeliveryID: d.ID, HubID: d.HubID, Status: d.Status, WeightKg: d.WeightKg,
		CreatedAt: d.CreatedAt, OccurredAt: time.Now().UTC(),
	}
	if d.DroneID != nil {
		e.DroneID = *d.DroneID
	}
	return e
}

// Telemetry es una muestra del vuelo: telemetry.events, Redis y WebSocket.
type Telemetry struct {
	DeliveryID string  `json:"delivery_id"`
	DroneID    string  `json:"drone_id"`
	Lat        float64 `json:"lat"`
	Lng        float64 `json:"lng"`
	Battery    int     `json:"battery"`
	Speed      float64 `json:"speed"`
}
