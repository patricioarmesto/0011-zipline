package report

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/patricioarmesto/0011-zipline/internal/domain"
)

func TestRowFromEvent(t *testing.T) {
	created := time.Date(2027, 3, 16, 12, 0, 0, 0, time.UTC)
	r := RowFromEvent(domain.DeliveryEvent{DeliveryID: "id", HubID: "hub-sur", Status: "delivered",
		WeightKg: 1.5, CreatedAt: created, OccurredAt: created.Add(42 * time.Second)})
	if r != (Row{Date: created.Unix(), DeliveryID: "id", HubID: "hub-sur", Status: "delivered", WeightKg: 1.5, DurationSec: 42}) {
		t.Fatalf("%+v", r)
	}
}

type fakeReader struct {
	msgs      []string
	committed int
}

func (f *fakeReader) FetchMessage(ctx context.Context) (kafka.Message, error) {
	if len(f.msgs) == 0 {
		<-ctx.Done()
		return kafka.Message{}, ctx.Err()
	}
	m := f.msgs[0]
	f.msgs = f.msgs[1:]
	return kafka.Message{Value: []byte(m)}, nil
}
func (f *fakeReader) CommitMessages(_ context.Context, m ...kafka.Message) error {
	f.committed += len(m)
	return nil
}

type fakeSink struct {
	fails int
	rows  []Row
	r     *fakeReader
	early bool
}

func (s *fakeSink) Insert(_ context.Context, rows []Row) error {
	s.early = s.early || s.r.committed > 0
	if s.fails > 0 {
		s.fails--
		return errors.New("clickhouse caído")
	}
	s.rows = append(s.rows, rows...)
	return nil
}

func TestBatchRetriesBeforeCommitAndSkipsGarbage(t *testing.T) {
	r := &fakeReader{msgs: []string{`{"delivery_id":"a","status":"queued"}`, `basura`, `{"delivery_id":"b","status":"queued"}`}}
	s := &fakeSink{fails: 2, r: r}
	if err := batch(context.Background(), r, s, 500, 20*time.Millisecond, time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if len(s.rows) != 2 || r.committed != 3 || s.early {
		t.Fatalf("rows=%d committed=%d early=%v", len(s.rows), r.committed, s.early)
	}
}

func TestStats(t *testing.T) {
	var queries []string
	answer := ""
	ch := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		queries = append(queries, string(b)+" ?"+r.URL.RawQuery)
		io.WriteString(w, answer)
	}))
	defer ch.Close()
	h := (&ClickHouse{URL: ch.URL}).Stats()
	get := func(q string) (int, string) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/stats"+q, nil))
		return w.Code, strings.TrimSpace(w.Body.String())
	}

	answer = `{"status":"delivered","count":2}` + "\n" + `{"status":"failed","count":1}` + "\n"
	if code, body := get("?by-status"); code != 200 || body != `[{"status":"delivered","count":2},{"status":"failed","count":1}]` {
		t.Fatalf("%d %s", code, body)
	}
	answer = ""
	if code, body := get("?by-day"); code != 200 || body != `[]` {
		t.Fatalf("%d %s", code, body)
	}
	answer = `{"avg_sec":0,"delivered":0}` + "\n"
	if code, body := get("?by-duration"); code != 200 || body != `{"avg_sec":0,"delivered":0}` {
		t.Fatalf("%d %s", code, body)
	}
	if code, _ := get(""); code != 400 {
		t.Fatalf("sin parámetro: %d", code)
	}
	if !strings.Contains(queries[0], "output_format_json_quote_64bit_integers=0") {
		t.Fatal("los count() llegarían como texto")
	}
}
