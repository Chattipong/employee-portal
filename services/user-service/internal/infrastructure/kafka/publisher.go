// Package kafka implements usecase.EventPublisher on Apache Kafka.
package kafka

import (
	"context"
	"strings"
	"time"

	"github.com/employee-portal/user-service/internal/domain"
	"github.com/employee-portal/user-service/internal/usecase"
	kafkago "github.com/segmentio/kafka-go"
)

type Publisher struct{ w *kafkago.Writer }

var _ usecase.EventPublisher = (*Publisher)(nil)

// NewPublisher writes to topic on the comma-separated brokers.
func NewPublisher(brokers, topic string, sec Security) *Publisher {
	return &Publisher{w: &kafkago.Writer{
		Transport:    &kafkago.Transport{TLS: sec.tlsConfig(), SASL: sec.mechanism()},
		Addr:         kafkago.TCP(strings.Split(brokers, ",")...),
		Topic:        topic,
		Balancer:     &kafkago.Hash{}, // same employee -> same partition -> ordered
		RequiredAcks: kafkago.RequireAll,
		BatchTimeout: 10 * time.Millisecond,
		WriteTimeout: 10 * time.Second,
	}}
}

func (p *Publisher) Publish(ctx context.Context, msgs []domain.OutboxMessage) error {
	out := make([]kafkago.Message, len(msgs))
	for i, m := range msgs {
		out[i] = kafkago.Message{
			Key:   []byte(m.AggregateID),
			Value: m.Payload,
			Headers: []kafkago.Header{
				{Key: "event_id", Value: []byte(m.ID)},
				{Key: "event_type", Value: []byte(m.EventType)},
			},
		}
	}
	return p.w.WriteMessages(ctx, out...)
}

func (p *Publisher) Close() error { return p.w.Close() }
