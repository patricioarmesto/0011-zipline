// Package flight calcula dónde está un dron. Es matemática pura: sin base, sin
// red y sin reloj propio.
//
// ¿Por qué así? La posición sale solo de (origen, destino, batería al despegar,
// tiempo transcurrido). El simulador no necesita recordar nada: si se reinicia,
// vuelve a calcular y sigue.
package flight

import (
	"math"
	"time"
)

// Speed es la velocidad simulada en m/s. Es bastante más que la de un dron real
// para que un viaje de 3 km dure unos 20 s y la demo se pueda mirar.
const Speed = 150.0

// Rectángulo permitido: CABA, aproximada. Ver ADR-003.
const (
	minLat, maxLat = -34.705, -34.527
	minLng, maxLng = -58.531, -58.335
)

type Point struct{ Lat, Lng float64 }

type Outcome int

const (
	InFlight Outcome = iota
	Arrived
	OutOfBounds
	OutOfBattery
)

type State struct {
	Pos     Point
	Battery int
	Outcome Outcome
}

// Evaluate devuelve el estado del vuelo a `elapsed` del despegue. Cada segundo
// es un tick: avanza un tramo y gasta 1 punto de batería.
func Evaluate(from, to Point, takeoffBattery int, elapsed time.Duration) State {
	steps := Ticks(from, to)
	// El tick se topea con la batería: aunque haya pasado una hora, el dron no
	// puede haber volado más de lo que le daba la carga.
	t := min(int(elapsed.Seconds()), steps, takeoffBattery)

	frac := float64(t) / float64(steps)
	pos := Point{from.Lat + (to.Lat-from.Lat)*frac, from.Lng + (to.Lng-from.Lng)*frac}
	if t == steps {
		pos = to // sin errores de redondeo en la llegada
	}
	s := State{Pos: pos, Battery: takeoffBattery - t, Outcome: InFlight}

	// El orden importa: fuera de zona es falla aunque justo sea el destino, y
	// llegar con 0% es llegar.
	switch {
	case pos.Lat < minLat || pos.Lat > maxLat || pos.Lng < minLng || pos.Lng > maxLng:
		s.Outcome = OutOfBounds
	case t == steps:
		s.Outcome = Arrived
	case s.Battery <= 0:
		s.Outcome = OutOfBattery
	}
	return s
}

// Ticks es cuántos segundos dura el vuelo y, por lo tanto, cuánta batería gasta.
func Ticks(from, to Point) int {
	return max(1, int(math.Ceil(Distance(from, to)/Speed)))
}

// Distance en metros por haversine: la Tierra es una esfera y a escala de una
// ciudad el error es despreciable.
func Distance(a, b Point) float64 {
	const radius = 6_371_000
	rad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat, dLng := rad(b.Lat-a.Lat), rad(b.Lng-a.Lng)
	h := math.Pow(math.Sin(dLat/2), 2) + math.Cos(rad(a.Lat))*math.Cos(rad(b.Lat))*math.Pow(math.Sin(dLng/2), 2)
	return 2 * radius * math.Asin(math.Sqrt(h))
}
