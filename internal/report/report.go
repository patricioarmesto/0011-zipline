// Package report copia los cambios de estado a ClickHouse y arma el dashboard.
//
// Postgres es la fuente de verdad de la entrega: ahí se decide qué dron vuela y
// en qué estado está cada pedido, con transacciones. ClickHouse es solo para
// reportes: recibe una copia por Kafka, puede ir unos segundos atrás y está
// hecho para contar millones de filas. Si se borra, no se pierde ninguna
// entrega; y las consultas pesadas no frenan la operación.
package report

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/patricioarmesto/0011-zipline/internal/domain"
)

// Row tiene los nombres de columna de deliveries_report.
type Row struct {
	Date        int64   `json:"date"` // segundos Unix
	DeliveryID  string  `json:"delivery_id"`
	HubID       string  `json:"hub_id"`
	Status      string  `json:"status"`
	WeightKg    float64 `json:"weight_kg"`
	DurationSec uint32  `json:"duration_sec"`
}

// RowFromEvent fecha la fila por la creación de la entrega: "entregas por día"
// es por día del pedido. duration_sec es cuánto lleva desde entonces.
func RowFromEvent(e domain.DeliveryEvent) Row {
	return Row{
		Date: e.CreatedAt.Unix(), DeliveryID: e.DeliveryID, HubID: e.HubID, Status: e.Status,
		WeightKg: e.WeightKg, DurationSec: uint32(max(0, e.OccurredAt.Sub(e.CreatedAt).Seconds())),
	}
}

type Reader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
}

type Sink interface {
	Insert(context.Context, []Row) error
}

// Consume arma lotes de hasta 500 filas o 2 s: ClickHouse rinde con pocos
// inserts grandes y sufre con muchos chicos.
func Consume(ctx context.Context, r Reader, s Sink) {
	for ctx.Err() == nil {
		if err := batch(ctx, r, s, 500, 2*time.Second, time.Second); err != nil {
			log.Printf("reports: %v", err)
			time.Sleep(time.Second)
		}
	}
}

// batch confirma el offset recién después del insert: ante una caída el lote se
// vuelve a leer ("al menos una vez"). Las consultas cuentan por delivery_id, así
// que una fila repetida no infla los números.
func batch(ctx context.Context, r Reader, s Sink, size int, wait, retry time.Duration) error {
	var msgs []kafka.Message
	var rows []Row
	deadline, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	for len(msgs) < size {
		m, err := r.FetchMessage(deadline)
		if err != nil {
			if deadline.Err() != nil {
				break
			}
			if len(msgs) == 0 {
				return err
			}
			break
		}
		msgs = append(msgs, m)
		var e domain.DeliveryEvent
		if err := json.Unmarshal(m.Value, &e); err != nil || e.DeliveryID == "" {
			// Sin Dead Letter Topic (fuera de alcance a propósito): se loguea.
			log.Printf("reports: evento ilegible, lo salteo: %q", m.Value)
			continue
		}
		rows = append(rows, RowFromEvent(e))
	}
	if len(msgs) == 0 {
		return nil
	}
	// Se reintenta el mismo lote: el lector ya avanzó y no lo va a repetir.
	for len(rows) > 0 {
		err := s.Insert(ctx, rows)
		if err == nil {
			break
		}
		log.Printf("reports: no pude insertar, reintento: %v", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retry):
		}
	}
	return r.CommitMessages(ctx, msgs...)
}

// ClickHouse habla por su interfaz HTTP: alcanza con net/http.
type ClickHouse struct{ URL, User, Password string }

var client = &http.Client{Timeout: 10 * time.Second}

func (c *ClickHouse) do(ctx context.Context, params url.Values, body io.Reader) ([]byte, error) {
	params.Set("database", "zipline")
	req, err := http.NewRequestWithContext(ctx, "POST", c.URL+"/?"+params.Encode(), body)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.User, c.Password)
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err == nil && res.StatusCode != 200 {
		err = fmt.Errorf("clickhouse %d: %s", res.StatusCode, b)
	}
	return b, err
}

func (c *ClickHouse) Insert(ctx context.Context, rows []Row) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	for _, r := range rows {
		if err := enc.Encode(r); err != nil {
			return err
		}
	}
	_, err := c.do(ctx, url.Values{"query": {"INSERT INTO deliveries_report FORMAT JSONEachRow"}}, &buf)
	return err
}

// Hay una fila por cambio de estado, así que un count() directo contaría cada
// entrega varias veces. Las consultas agrupan primero por entrega y se quedan
// con el estado más avanzado.
var queries = map[string]string{
	"by-status": `SELECT last AS status, count() AS count FROM (
		SELECT argMax(status, indexOf(['queued','assigned','flying','delivered','failed'], status)) AS last
		FROM deliveries_report GROUP BY delivery_id
	) GROUP BY last ORDER BY last`,
	"by-day": `SELECT toDate(date) AS day, uniqExact(delivery_id) AS count
		FROM deliveries_report GROUP BY day ORDER BY day`,
	"by-duration": `SELECT ifNull(avgOrNull(d), 0) AS avg_sec, count() AS delivered FROM (
		SELECT max(duration_sec) AS d FROM deliveries_report WHERE status = 'delivered' GROUP BY delivery_id
	)`,
}

// Stats atiende GET /api/stats?by-status | ?by-day | ?by-duration.
func (c *ClickHouse) Stats() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for name, sql := range queries {
			if !r.URL.Query().Has(name) {
				continue
			}
			// Sin esto ClickHouse manda los enteros de 64 bits como texto.
			b, err := c.do(r.Context(), url.Values{"output_format_json_quote_64bit_integers": {"0"}},
				strings.NewReader(sql+" FORMAT JSONEachRow"))
			if err != nil {
				log.Printf("reports: %v", err)
				http.Error(w, `{"error":"no pude consultar los reportes"}`, 502)
				return
			}
			rows := []json.RawMessage{}
			for _, line := range bytes.Split(bytes.TrimSpace(b), []byte("\n")) {
				if len(line) > 0 {
					rows = append(rows, line)
				}
			}
			var out any = rows
			if name == "by-duration" && len(rows) == 1 {
				out = rows[0] // es un solo número, no una lista
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(out)
			return
		}
		http.Error(w, `{"error":"usá ?by-status, ?by-day o ?by-duration"}`, 400)
	})
}
