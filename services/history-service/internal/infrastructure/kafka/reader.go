package kafka

import (
	"strings"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

// NewReader joins the consumer group on the comma-separated brokers. Offsets are
// committed by the caller, and a new group reads from the beginning.
func NewReader(brokers, group, topic string, sec Security) *kafkago.Reader {
	return kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:     strings.Split(brokers, ","),
		GroupID:     group,
		Topic:       topic,
		StartOffset: kafkago.FirstOffset,
		MinBytes:    1,
		MaxBytes:    1 << 20,
		Dialer: &kafkago.Dialer{
			Timeout:       10 * time.Second,
			DualStack:     true,
			TLS:           sec.tlsConfig(),
			SASLMechanism: sec.mechanism(),
		},
	})
}
