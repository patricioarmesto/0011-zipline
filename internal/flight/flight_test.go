package flight

import (
	"testing"
	"time"
)

var (
	centro = Point{-34.6037, -58.3816}
	norte  = Point{-34.5600, -58.4600}
)

func TestEvaluate(t *testing.T) {
	cases := []struct {
		name     string
		from, to Point
		elapsed  time.Duration
		outcome  Outcome
		battery  int
	}{
		{"llega", centro, Point{-34.60, -58.38}, 3 * time.Second, Arrived, 97},
		{"antes de salir de CABA", centro, Point{-34.60, -58.20}, 28 * time.Second, InFlight, 72},
		{"sale de CABA", centro, Point{-34.60, -58.20}, 29 * time.Second, OutOfBounds, 71},
		{"con 1% todavía vuela", norte, Point{-34.70, -58.36}, 99 * time.Second, InFlight, 1},
		{"se queda sin batería", norte, Point{-34.70, -58.36}, 100 * time.Second, OutOfBattery, 0},
		// El simulador estuvo caído una hora: no puede "llegar" gratis.
		{"vuelve tarde", norte, Point{-34.70, -58.36}, time.Hour, OutOfBattery, 0},
	}
	for _, c := range cases {
		s := Evaluate(c.from, c.to, 100, c.elapsed)
		if s.Outcome != c.outcome || s.Battery != c.battery {
			t.Errorf("%s: outcome=%v battery=%d, quería %v %d", c.name, s.Outcome, s.Battery, c.outcome, c.battery)
		}
	}
	if s := Evaluate(centro, Point{-34.60, -58.38}, 100, 3*time.Second); s.Pos != (Point{-34.60, -58.38}) {
		t.Errorf("al llegar la posición es el destino, fue %v", s.Pos)
	}
}
