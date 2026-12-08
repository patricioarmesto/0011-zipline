// Package positions guarda en Redis el último punto conocido de cada dron.
package positions

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/patricioarmesto/0011-zipline/internal/domain"
)

// TTL: si un dron deja de reportar, a los 10 s su posición desaparece. Es mejor
// no mostrar nada que mostrar un dato viejo como actual.
const TTL = 10 * time.Second

type Redis struct{ c *redis.Client }

func New(addr string) *Redis { return &Redis{redis.NewClient(&redis.Options{Addr: addr})} }

func key(droneID string) string { return "drone:" + droneID + ":pos" }

func (r *Redis) Set(ctx context.Context, t domain.Telemetry) error {
	b, err := json.Marshal(t)
	if err != nil {
		return err
	}
	return r.c.Set(ctx, key(t.DroneID), b, TTL).Err()
}

// Get devuelve nil sin error si no hay posición vigente.
func (r *Redis) Get(ctx context.Context, droneID string) ([]byte, error) {
	b, err := r.c.Get(ctx, key(droneID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	return b, err
}
