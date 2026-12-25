// Package kafka builds the Kafka consumer.
package kafka

import (
	"crypto/tls"

	"github.com/segmentio/kafka-go/sasl"
	"github.com/segmentio/kafka-go/sasl/plain"
)

// Security is how to reach a protected broker. The zero value is a plaintext,
// unauthenticated connection (local development). Azure Event Hubs needs TLS,
// username "$ConnectionString" and the connection string as the password.
type Security struct {
	TLS      bool
	Username string
	Password string
}

func (s Security) tlsConfig() *tls.Config {
	if !s.TLS {
		return nil
	}
	return &tls.Config{MinVersion: tls.VersionTLS12}
}

func (s Security) mechanism() sasl.Mechanism {
	if s.Username == "" {
		return nil
	}
	return plain.Mechanism{Username: s.Username, Password: s.Password}
}
