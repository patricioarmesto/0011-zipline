package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/patricioarmesto/0011-zipline/internal/domain"
	"github.com/patricioarmesto/0011-zipline/internal/flight"
)

// Flight es una entrega en el aire más el punto del que salió.
type Flight struct {
	Delivery domain.Delivery
	From     flight.Point
}

// Flying lista los vuelos en curso. El origen es la posición del dron, que es la
// de su hub: Postgres no sigue al dron mientras vuela.
func (s *Store) Flying(ctx context.Context) ([]Flight, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT d.*, dr.lat, dr.lng
		 FROM (SELECT `+columns+` FROM deliveries WHERE status = 'flying') d
		 JOIN drones dr ON dr.id = d.drone_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Flight
	for rows.Next() {
		var f Flight
		if f.Delivery, err = scan(rows, &f.From.Lat, &f.From.Lng); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// Finish cierra un vuelo: entrega y dron cambian juntos. Devuelve false si ya no
// estaba en flying, para no anunciar dos veces el mismo final.
func (s *Store) Finish(ctx context.Context, id, status, droneStatus string, battery int) (domain.Delivery, bool, error) {
	var none domain.Delivery
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return none, false, err
	}
	defer tx.Rollback()
	d, err := scan(tx.QueryRowContext(ctx,
		`UPDATE deliveries SET status = $2 WHERE id = $1 AND status = 'flying' RETURNING `+columns, id, status))
	if errors.Is(err, sql.ErrNoRows) {
		return none, false, nil
	}
	if err != nil {
		return none, false, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE drones SET status = $2, battery = $3 WHERE id = $1`,
		d.DroneID, droneStatus, battery); err != nil {
		return none, false, err
	}
	return d, true, tx.Commit()
}
