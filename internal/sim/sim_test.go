package sim

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/patricioarmesto/0011-zipline/internal/domain"
	"github.com/patricioarmesto/0011-zipline/internal/flight"
	"github.com/patricioarmesto/0011-zipline/internal/store"
)

type fake struct {
	flights  []store.Flight
	finished []string
	already  bool // Finish dice que ya no estaba en flying
	topics   []string
	sets     []domain.Telemetry
	redisErr error
}

func (f *fake) Flying(context.Context) ([]store.Flight, error) { return f.flights, nil }
func (f *fake) Finish(_ context.Context, id, status, drone string, _ int) (domain.Delivery, bool, error) {
	f.finished = append(f.finished, status+"/"+drone)
	return domain.Delivery{ID: id, Status: status}, !f.already, nil
}
func (f *fake) Publish(_ context.Context, topic, _ string, _ any) error {
	f.topics = append(f.topics, topic)
	return nil
}
func (f *fake) Set(_ context.Context, t domain.Telemetry) error {
	f.sets = append(f.sets, t)
	return f.redisErr
}

var now = time.Date(2027, 3, 16, 12, 0, 0, 0, time.UTC)

func flying(lat, lng float64, ago time.Duration) store.Flight {
	drone, battery, took := "drone-centro-1", 100, now.Add(-ago)
	return store.Flight{
		Delivery: domain.Delivery{ID: "d1", DroneID: &drone, DestLat: lat, DestLng: lng,
			BatteryAtTakeoff: &battery, TookOffAt: &took},
		From: flight.Point{Lat: -34.6037, Lng: -58.3816},
	}
}

func tick(t *testing.T, f *fake) {
	t.Helper()
	if err := Tick(context.Background(), now, Deps{Store: f, Pub: f, Positions: f}); err != nil {
		t.Fatal(err)
	}
}

func TestInFlight(t *testing.T) {
	f := &fake{flights: []store.Flight{flying(-34.60, -58.38, time.Second)}}
	tick(t, f)
	if len(f.finished) != 0 || len(f.sets) != 1 || len(f.topics) != 1 || f.topics[0] != "telemetry.events" {
		t.Fatalf("%+v", f)
	}
	if s := f.sets[0]; s.Battery != 99 || s.Speed != 150 || s.DroneID != "drone-centro-1" || s.DeliveryID != "d1" {
		t.Fatalf("telemetría = %+v", s)
	}
}

func TestOutcomes(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)
	cases := []struct {
		name     string
		flight   store.Flight
		want     string
		wantsLog string
	}{
		{"llega", flying(-34.60, -58.38, 3*time.Second), "delivered/available", ""},
		{"geofencing", flying(-34.60, -58.20, 29*time.Second), "failed/maintenance", "fuera de CABA"},
		{"batería", flying(-34.70, -58.52, 100*time.Second), "failed/maintenance", "sin batería"},
	}
	for _, c := range cases {
		logs.Reset()
		f := &fake{flights: []store.Flight{c.flight}}
		tick(t, f)
		if len(f.finished) != 1 || f.finished[0] != c.want || !strings.Contains(logs.String(), c.wantsLog) {
			t.Errorf("%s: finished=%v log=%q", c.name, f.finished, logs.String())
		}
		if len(f.topics) != 2 || f.topics[1] != "deliveries.events" {
			t.Errorf("%s: topics=%v", c.name, f.topics)
		}
	}
}

func TestNoEventIfAlreadyFinished(t *testing.T) {
	f := &fake{flights: []store.Flight{flying(-34.60, -58.38, time.Minute)}, already: true}
	tick(t, f)
	if len(f.topics) != 1 {
		t.Fatalf("topics = %v", f.topics)
	}
}

func TestRedisDownDoesNotStopTheFlight(t *testing.T) {
	f := &fake{flights: []store.Flight{flying(-34.60, -58.38, 3*time.Second)}, redisErr: errors.New("sin redis")}
	tick(t, f)
	if len(f.finished) != 1 {
		t.Fatalf("finished = %v", f.finished)
	}
}

// Kafka caído: publicar se cuelga hasta que vence su plazo.
type hungKafka struct{ *fake }

func (h hungKafka) Publish(ctx context.Context, _, _ string, _ any) error {
	<-ctx.Done()
	return ctx.Err()
}

type strictStore struct{ *fake }

func (s strictStore) Finish(ctx context.Context, id, status, drone string, b int) (domain.Delivery, bool, error) {
	if err := ctx.Err(); err != nil {
		return domain.Delivery{}, false, err
	}
	return s.fake.Finish(ctx, id, status, drone, b)
}

func TestKafkaDownDoesNotKeepTheFlightOpen(t *testing.T) {
	f := &fake{flights: []store.Flight{flying(-34.60, -58.38, 3*time.Second)}}
	if err := Tick(context.Background(), now, Deps{Store: strictStore{f}, Pub: hungKafka{f}, Positions: f}); err != nil {
		t.Fatal(err)
	}
	if len(f.finished) != 1 {
		t.Fatalf("el vuelo quedó abierto: finished = %v", f.finished)
	}
}
