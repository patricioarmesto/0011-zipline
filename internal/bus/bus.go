// Package bus publica y consume los topics de Kafka.
//
// ¿Por qué Kafka entre los servicios? Quien produce solo anuncia "pasó esto".
// El WebSocket y los reportes leen cada uno a su ritmo: sumar otro lector no
// toca al que publica.
package bus

import (
	"context"
	"encoding/json"
	"log"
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

// Tail lee un topic desde el final y sin consumer group. Es lo que quiere el
// mapa: solo lo que pasa ahora, y que cada instancia de la API reciba todo.
func Tail(ctx context.Context, broker, topic string, handle func(key string, value []byte)) {
	r := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{broker}, Topic: topic, Partition: 0, MaxWait: 500 * time.Millisecond})
	defer r.Close()
	if err := r.SetOffset(kafka.LastOffset); err != nil {
		log.Printf("kafka: %v", err)
	}
	for ctx.Err() == nil {
		m, err := r.ReadMessage(ctx)
		if err != nil {
			log.Printf("kafka: no pude leer %s: %v", topic, err)
			time.Sleep(time.Second)
			continue
		}
		handle(string(m.Key), m.Value)
	}
}

// NewReader crea un consumidor con consumer group: Kafka recuerda hasta dónde
// leyó, y cada grupo recibe todos los eventos por su cuenta.
func NewReader(broker, group, topic string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{broker}, GroupID: group, Topic: topic,
		StartOffset: kafka.FirstOffset, MaxWait: 500 * time.Millisecond,
	})
}
