// Package bus publica y consume los topics de Kafka.
//
// ¿Por qué Kafka entre los servicios? Quien produce solo anuncia "pasó esto".
// El WebSocket y los reportes leen cada uno a su ritmo: sumar otro lector no
// toca al que publica.
package bus

import (
	"context"
	"encoding/json"
	"time"

	"github.com/segmentio/kafka-go"
)

type Writer struct{ w *kafka.Writer }

func NewWriter(broker string) *Writer {
	return &Writer{&kafka.Writer{
		Addr: kafka.TCP(broker),
		// La clave es la entrega: sus eventos caen en la misma partición y se
		// leen en el orden en que se publicaron.
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		BatchTimeout: 10 * time.Millisecond,
		WriteTimeout: 5 * time.Second,
	}}
}

func (w *Writer) Publish(ctx context.Context, topic, key string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return w.w.WriteMessages(ctx, kafka.Message{Topic: topic, Key: []byte(key), Value: b})
}
