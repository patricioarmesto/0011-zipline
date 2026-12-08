package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"

	"github.com/patricioarmesto/0011-zipline/internal/domain"
)

var (
	ErrNotFound = errors.New("la entrega no existe")
	ErrConflict = errors.New("la entrega no está en assigned")
)

// AssignAll recorre las entregas en queued, de la más vieja a la más nueva. A
// cada una le busca dron en el hub más cercano que sirva y, dentro de ese hub,
// el de más batería. Un dron que no llega al destino no "casi llega": se cae con
// el paquete, así que es mejor hacer esperar el pedido.
func (s *Store) AssignAll(ctx context.Context) ([]domain.Delivery, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id FROM deliveries WHERE status = 'queued' ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var out []domain.Delivery
	for _, id := range ids {
		d, ok, err := s.assign(ctx, id)
		if err != nil {
			return out, err
		}
		if ok {
			out = append(out, d)
		}
	}
	return out, nil
}

// assign es una transacción por entrega: o cambian las dos filas o ninguna.
// FOR UPDATE SKIP LOCKED permite correr dos asignadores sin que elijan lo mismo:
// el segundo saltea lo que el primero tiene tomado.
func (s *Store) assign(ctx context.Context, id string) (domain.Delivery, bool, error) {
	var none domain.Delivery
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return none, false, err
	}
	defer tx.Rollback()

	var hub, drone string
	var lat, lng float64
	err = tx.QueryRowContext(ctx,
		`SELECT hub_id, dest_lat, dest_lng FROM deliveries WHERE id = $1 AND status = 'queued' FOR UPDATE SKIP LOCKED`,
		id).Scan(&hub, &lat, &lng)
	if errors.Is(err, sql.ErrNoRows) {
		return none, false, nil
	}
	if err != nil {
		return none, false, err
	}
	for _, c := range domain.Candidates(hub, lat, lng) {
		err = tx.QueryRowContext(ctx,
			`SELECT id FROM drones WHERE hub_id = $1 AND status = 'available' AND battery >= $2
			 ORDER BY battery DESC, id LIMIT 1 FOR UPDATE SKIP LOCKED`, c.HubID, c.MinBattery).Scan(&drone)
		if errors.Is(err, sql.ErrNoRows) {
			continue // este hub no puede: se prueba el siguiente
		}
		if err != nil {
			return none, false, err
		}
		hub = c.HubID
		break
	}
	if drone == "" {
		return none, false, nil // sigue en queued; se reintenta en el próximo ciclo
	}
	d, err := scan(tx.QueryRowContext(ctx,
		`UPDATE deliveries SET status = 'assigned', drone_id = $2, hub_id = $3 WHERE id = $1 RETURNING `+columns, id, drone, hub))
	if err != nil {
		return none, false, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE drones SET status = 'busy' WHERE id = $1`, drone); err != nil {
		return none, false, err
	}
	return d, true, tx.Commit()
}

// Recharge simula la carga en el hub: solo los drones ociosos suman batería.
func (s *Store) Recharge(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE drones SET battery = LEAST(100, battery + 10) WHERE status = 'available' AND battery < 100`)
	return err
}

// Dispatch pasa de assigned a flying en un solo UPDATE condicional: si llegan
// dos a la vez (doble clic), uno solo encuentra la fila en assigned.
func (s *Store) Dispatch(ctx context.Context, id string) (domain.Delivery, error) {
	d, err := scan(s.DB.QueryRowContext(ctx,
		`UPDATE deliveries SET status = 'flying', took_off_at = now(),
		        battery_at_takeoff = (SELECT battery FROM drones WHERE drones.id = deliveries.drone_id)
		 WHERE id = $1 AND status = 'assigned' RETURNING `+columns, id))
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "22P02" { // el id no es un uuid
		return d, ErrNotFound
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return d, err
	}
	var exists bool
	if err := s.DB.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM deliveries WHERE id = $1)`, id).Scan(&exists); err != nil {
		return d, err
	}
	if exists {
		return d, ErrConflict
	}
	return d, ErrNotFound
}
