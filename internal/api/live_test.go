package api

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/patricioarmesto/0011-zipline/internal/realtime"
)

type fakePos map[string]string

func (p fakePos) Get(_ context.Context, id string) ([]byte, error) {
	if v, ok := p[id]; ok {
		return []byte(v), nil
	}
	return nil, nil
}

func live() *API {
	a := New(&fakeStore{}, &fakePub{})
	a.Positions = fakePos{"drone-sur-1": `{"lat":1}`}
	a.Hub = realtime.NewHub()
	return a
}

func TestPosition(t *testing.T) {
	h := live().Routes()
	if w := do(h, "GET", "/drones/drone-sur-1/position", ""); w.Code != 200 || w.Body.String() != `{"lat":1}` {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := do(h, "GET", "/drones/otro/position", ""); w.Code != 404 {
		t.Fatalf("%d", w.Code)
	}
}

func TestWebSocket(t *testing.T) {
	a := live()
	if w := do(a.Routes(), "GET", "/ws", ""); w.Code != 400 {
		t.Fatalf("sin delivery_id: %d", w.Code)
	}
	srv := httptest.NewServer(a.Routes())
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, strings.Replace(srv.URL, "http", "ws", 1)+"/ws?delivery_id=d1", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	a.Hub.Publish("d1", []byte(`{"battery":9}`))
	if _, msg, err := c.Read(ctx); err != nil || string(msg) != `{"battery":9}` {
		t.Fatalf("%s %v", msg, err)
	}
}
