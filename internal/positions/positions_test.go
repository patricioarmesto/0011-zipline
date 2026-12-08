package positions

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"github.com/patricioarmesto/0011-zipline/internal/domain"
)

func TestSetGetExpires(t *testing.T) {
	m := miniredis.RunT(t)
	r, ctx := New(m.Addr()), context.Background()
	if err := r.Set(ctx, domain.Telemetry{DroneID: "drone-sur-1", Battery: 80}); err != nil {
		t.Fatal(err)
	}
	if ttl := m.TTL("drone:drone-sur-1:pos"); ttl != 10*time.Second {
		t.Fatalf("ttl = %v", ttl)
	}
	if b, err := r.Get(ctx, "drone-sur-1"); err != nil || !strings.Contains(string(b), `"battery":80`) {
		t.Fatalf("%s %v", b, err)
	}
	m.FastForward(11 * time.Second)
	if b, err := r.Get(ctx, "drone-sur-1"); b != nil || err != nil {
		t.Fatalf("vencida: %s %v", b, err)
	}
}
