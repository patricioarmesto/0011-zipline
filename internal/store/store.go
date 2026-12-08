// Package store es todo el SQL contra Postgres, la fuente de verdad: qué
// entregas existen, en qué estado están y qué hace cada dron.
package store

import (
	"context"
	"database/sql"

	_ "github.com/lib/pq" // driver "postgres"

	"github.com/patricioarmesto/0011-zipline/internal/domain"
)

type Store struct{ DB *sql.DB }

func Open(dsn string) (*Store, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	return &Store{DB: db}, db.Ping()
}

// columns va siempre en el mismo orden que scan.
const columns = `id, hub_id, dest_lat, dest_lng, weight_kg, drone_id, status, battery_at_takeoff, created_at, took_off_at`

type scanner interface{ Scan(...any) error }

func scan(row scanner, extra ...any) (domain.Delivery, error) {
	var d domain.Delivery
	err := row.Scan(append([]any{&d.ID, &d.HubID, &d.DestLat, &d.DestLng, &d.WeightKg, &d.DroneID,
		&d.Status, &d.BatteryAtTakeoff, &d.CreatedAt, &d.TookOffAt}, extra...)...)
	return d, err
}

func (s *Store) Create(ctx context.Context, n domain.NewDelivery) (domain.Delivery, error) {
	return scan(s.DB.QueryRowContext(ctx,
		`INSERT INTO deliveries (hub_id, dest_lat, dest_lng, weight_kg, status)
		 VALUES ($1, $2, $3, $4, $5) RETURNING `+columns,
		n.HubID, *n.DestLat, *n.DestLng, *n.WeightKg, domain.Queued))
}

func (s *Store) List(ctx context.Context) ([]domain.Delivery, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+columns+` FROM deliveries ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Delivery{} // [] y no null en el JSON
	for rows.Next() {
		d, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
