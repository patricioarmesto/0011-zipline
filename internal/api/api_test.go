package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/patricioarmesto/0011-zipline/internal/domain"
	"github.com/patricioarmesto/0011-zipline/internal/store"
)

type fakeStore struct{ created int }

func (s *fakeStore) Create(_ context.Context, n domain.NewDelivery) (domain.Delivery, error) {
	s.created++
	return domain.Delivery{ID: "d1", HubID: n.HubID, WeightKg: *n.WeightKg, Status: domain.Queued}, nil
}
func (s *fakeStore) List(context.Context) ([]domain.Delivery, error) { return []domain.Delivery{}, nil }

type fakePub struct {
	topics []string
	err    error
}

func (p *fakePub) Publish(_ context.Context, topic, _ string, _ any) error {
	p.topics = append(p.topics, topic)
	return p.err
}

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

const valid = `{"hub_id":"hub-centro","dest_lat":-34.60,"dest_lng":-58.38,"weight_kg":1.2}`

func TestHealth(t *testing.T) {
	if w := do(New(&fakeStore{}, &fakePub{}).Routes(), "GET", "/health", ""); w.Code != 200 {
		t.Fatalf("code = %d", w.Code)
	}
}

func TestCreateQueuedAndPublishes(t *testing.T) {
	s, p := &fakeStore{}, &fakePub{}
	w := do(New(s, p).Routes(), "POST", "/deliveries", valid)
	var d domain.Delivery
	json.Unmarshal(w.Body.Bytes(), &d)
	if w.Code != 201 || d.Status != "queued" {
		t.Fatalf("code = %d, status = %q", w.Code, d.Status)
	}
	if len(p.topics) != 1 || p.topics[0] != "deliveries.events" {
		t.Fatalf("eventos = %v", p.topics)
	}
}

func TestCreateRejects(t *testing.T) {
	for _, body := range []string{
		`{"hub_id":"hub-centro","dest_lat":-34.6,"dest_lng":-58.38,"weight_kg":2.5}`,
		`{"hub_id":"hub-centro","dest_lng":-58.38,"weight_kg":1}`,
		`no es json`,
	} {
		s := &fakeStore{}
		if w := do(New(s, &fakePub{}).Routes(), "POST", "/deliveries", body); w.Code != 400 || s.created != 0 {
			t.Errorf("%s: code = %d, created = %d", body, w.Code, s.created)
		}
	}
}

func TestCreateSurvivesKafkaDown(t *testing.T) {
	w := do(New(&fakeStore{}, &fakePub{err: errors.New("sin kafka")}).Routes(), "POST", "/deliveries", valid)
	if w.Code != 201 {
		t.Fatalf("code = %d", w.Code)
	}
}

func TestHubs(t *testing.T) {
	var hubs []domain.Hub
	json.Unmarshal(do(New(&fakeStore{}, &fakePub{}).Routes(), "GET", "/hubs", "").Body.Bytes(), &hubs)
	if len(hubs) != 3 {
		t.Fatalf("hubs = %v", hubs)
	}
}

func (s *fakeStore) Dispatch(_ context.Context, id string) (domain.Delivery, error) {
	switch id {
	case "ok":
		return domain.Delivery{ID: id, Status: domain.Flying}, nil
	case "queued":
		return domain.Delivery{}, store.ErrConflict
	}
	return domain.Delivery{}, store.ErrNotFound
}

func TestDispatch(t *testing.T) {
	for id, want := range map[string]int{"ok": 200, "queued": 409, "abc": 404} {
		p := &fakePub{}
		w := do(New(&fakeStore{}, p).Routes(), "POST", "/deliveries/"+id+"/dispatch", "")
		if w.Code != want || (want == 200) != (len(p.topics) == 1) {
			t.Errorf("%s: code = %d, eventos = %v", id, w.Code, p.topics)
		}
	}
}
