package store

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/patricioarmesto/0011-zipline/internal/domain"
)

// Estos tests pegan contra un Postgres real: la regla de asignación ES el SQL.
// Usan una base aparte (ver README) porque la vacían.
func setup(t *testing.T) *Store {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("sin TEST_POSTGRES_DSN")
	}
	s, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.DB.Close() })
	exec(t, s, `DELETE FROM deliveries`)
	exec(t, s, `UPDATE drones SET battery = 100, status = 'available'`)
	return s
}

func exec(t *testing.T, s *Store, q string) {
	t.Helper()
	if _, err := s.DB.Exec(q); err != nil {
		t.Fatal(err)
	}
}

func create(t *testing.T, s *Store, hub string) domain.Delivery {
	t.Helper()
	lat, lng, w := -34.60, -58.38, 1.0
	d, err := s.Create(context.Background(), domain.NewDelivery{HubID: hub, DestLat: &lat, DestLng: &lng, WeightKg: &w})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func assign(t *testing.T, s *Store) []domain.Delivery {
	t.Helper()
	ds, err := s.AssignAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return ds
}

func TestAssignNeverSharesADrone(t *testing.T) {
	s := setup(t)
	first := create(t, s, "hub-centro")
	create(t, s, "hub-centro")
	create(t, s, "hub-centro")
	got := assign(t, s)
	if len(got) != 2 || *got[0].DroneID == *got[1].DroneID || got[0].ID != first.ID || got[0].Status != "assigned" {
		t.Fatalf("asignadas = %+v", got)
	}
	if again := assign(t, s); len(again) != 0 {
		t.Fatalf("la tercera tiene que seguir en queued, se asignó %+v", again)
	}
}

func TestAssignPicksMostBatteryAtLeast30(t *testing.T) {
	s := setup(t)
	exec(t, s, `UPDATE drones SET battery = 50 WHERE id = 'drone-centro-1'`)
	exec(t, s, `UPDATE drones SET battery = 80 WHERE id = 'drone-centro-2'`)
	create(t, s, "hub-centro")
	if got := assign(t, s); len(got) != 1 || *got[0].DroneID != "drone-centro-2" {
		t.Fatalf("asignadas = %+v", got)
	}

	s = setup(t)
	exec(t, s, `UPDATE drones SET battery = 29 WHERE hub_id = 'hub-centro'`)
	create(t, s, "hub-centro")
	if got := assign(t, s); len(got) != 0 { // los de otros hubs tienen 100 y no cuentan
		t.Fatalf("con 29%% no se asigna: %+v", got)
	}
	exec(t, s, `UPDATE drones SET battery = 30 WHERE id = 'drone-centro-1'`)
	if got := assign(t, s); len(got) != 1 {
		t.Fatalf("con 30%% sí: %+v", got)
	}
}

func TestRechargeOnlyAvailable(t *testing.T) {
	s := setup(t)
	exec(t, s, `UPDATE drones SET battery = 95 WHERE id = 'drone-norte-1'`)
	exec(t, s, `UPDATE drones SET battery = 40, status = 'busy' WHERE id = 'drone-norte-2'`)
	exec(t, s, `UPDATE drones SET battery = 0, status = 'maintenance' WHERE id = 'drone-sur-1'`)
	if err := s.Recharge(context.Background()); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]int{"drone-norte-1": 100, "drone-norte-2": 40, "drone-sur-1": 0} {
		var got int
		s.DB.QueryRow(`SELECT battery FROM drones WHERE id = $1`, id).Scan(&got)
		if got != want {
			t.Errorf("%s = %d, quería %d", id, got, want)
		}
	}
}

func TestDispatchOnce(t *testing.T) {
	s, ctx := setup(t), context.Background()
	d := create(t, s, "hub-centro")
	if _, err := s.Dispatch(ctx, d.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("queued no despega: %v", err)
	}
	assign(t, s)
	got, err := s.Dispatch(ctx, d.ID)
	if err != nil || got.Status != "flying" || got.TookOffAt == nil || *got.BatteryAtTakeoff != 100 {
		t.Fatalf("dispatch = %+v, %v", got, err)
	}
	if _, err := s.Dispatch(ctx, d.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("segundo dispatch: %v", err)
	}
	for _, id := range []string{"abc", "00000000-0000-0000-0000-000000000000"} {
		if _, err := s.Dispatch(ctx, id); !errors.Is(err, ErrNotFound) {
			t.Fatalf("%s: %v", id, err)
		}
	}
}

func TestFlyingAndFinish(t *testing.T) {
	s, ctx := setup(t), context.Background()
	d := create(t, s, "hub-centro")
	assign(t, s)
	s.Dispatch(ctx, d.ID)
	fs, err := s.Flying(ctx)
	if err != nil || len(fs) != 1 || fs[0].From.Lat != -34.6037 || fs[0].Delivery.ID != d.ID {
		t.Fatalf("flying = %+v, %v", fs, err)
	}
	got, ok, err := s.Finish(ctx, d.ID, "delivered", "available", 97)
	if err != nil || !ok || got.Status != "delivered" {
		t.Fatalf("finish = %+v %v %v", got, ok, err)
	}
	var status string
	var battery int
	s.DB.QueryRow(`SELECT status, battery FROM drones WHERE id = $1`, *got.DroneID).Scan(&status, &battery)
	if status != "available" || battery != 97 {
		t.Fatalf("dron = %s %d", status, battery)
	}
	if _, ok, err := s.Finish(ctx, d.ID, "failed", "maintenance", 0); ok || err != nil {
		t.Fatalf("no se termina dos veces: %v %v", ok, err)
	}
}

func createAt(t *testing.T, s *Store, hub string, lat, lng float64) domain.Delivery {
	t.Helper()
	w := 1.0
	d, err := s.Create(context.Background(), domain.NewDelivery{HubID: hub, DestLat: &lat, DestLng: &lng, WeightKg: &w})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestAssignNeedsBatteryForTheTrip(t *testing.T) {
	s := setup(t)
	exec(t, s, `UPDATE drones SET battery = 70 WHERE hub_id = 'hub-norte'`)
	createAt(t, s, "hub-norte", -34.665, -58.43) // unos 80 s de vuelo
	if got := assign(t, s); len(got) != 0 {
		t.Fatalf("con 70%% no llega: %+v", got)
	}
	exec(t, s, `UPDATE drones SET battery = 90 WHERE id = 'drone-norte-2'`)
	if got := assign(t, s); len(got) != 1 || *got[0].DroneID != "drone-norte-2" {
		t.Fatalf("asignadas = %+v", got)
	}
}

func TestAssignAutomaticTakesNearestHubThenNext(t *testing.T) {
	s := setup(t)
	one := func(want string) {
		t.Helper()
		createAt(t, s, "", -34.665, -58.43)
		got := assign(t, s)
		if len(got) != 1 || got[0].HubID != want {
			t.Fatalf("quería %s, asignadas = %+v", want, got)
		}
	}
	one("hub-sur")
	one("hub-sur")
	one("hub-centro")                                                        // Sur sin drones
	exec(t, s, `UPDATE drones SET battery = 50 WHERE hub_id = 'hub-centro'`) // desde Centro hacen falta 55
	one("hub-norte")
}
