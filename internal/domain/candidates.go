package domain

import (
	"cmp"
	"slices"

	"github.com/patricioarmesto/0011-zipline/internal/flight"
)

// MinBattery es el piso para aceptar un viaje, por corto que sea: deja margen
// para lo que la simulación no modela. Ver ADR-001.
const MinBattery = 30

// Candidate es un hub que puede hacer la entrega y la carga que tiene que tener
// su dron.
type Candidate struct {
	HubID      string
	MinBattery int
}

// Candidates devuelve los hubs que sirven para un destino, del más cercano al más
// lejano. Con hubID vacío compiten todos; con uno elegido, solo ese.
//
// Batería suficiente es el mayor entre el piso y los segundos de vuelo (1 punto
// por segundo). Un hub desde el que ni con 100% se llega queda afuera.
func Candidates(hubID string, lat, lng float64) []Candidate {
	var out []Candidate
	for _, h := range Hubs {
		if hubID != "" && h.ID != hubID {
			continue
		}
		ticks := flight.Ticks(flight.Point{Lat: h.Lat, Lng: h.Lng}, flight.Point{Lat: lat, Lng: lng})
		if need := max(MinBattery, ticks); need <= 100 {
			out = append(out, Candidate{h.ID, need})
		}
	}
	// La batería necesaria crece con la distancia; el empate bajo el piso se
	// resuelve con la distancia real.
	distance := func(c Candidate) float64 {
		h, _ := HubByID(c.HubID)
		return flight.Distance(flight.Point{Lat: h.Lat, Lng: h.Lng}, flight.Point{Lat: lat, Lng: lng})
	}
	slices.SortFunc(out, func(a, b Candidate) int { return cmp.Compare(distance(a), distance(b)) })
	return out
}
