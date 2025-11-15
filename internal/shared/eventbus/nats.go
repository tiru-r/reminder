package eventbus

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

// EventBus defines the interface for event publishing and subscribing
type EventBus interface {
	Publish(subject string, data interface{}) error
	Subscribe(subject string, handler func(data []byte)) error
	Close() error
}

// NATSEventBus implements EventBus using NATS messaging system
type NATSEventBus struct {
	server *server.Server
	conn   *nats.Conn
}

// NewNATSEventBus creates a new NATS event bus with embedded server
func NewNATSEventBus() (*NATSEventBus, error) {
	// Try a few different ports in case 4222 is somehow in use
	ports := []int{4222, 4223, 4224}
	
	for _, port := range ports {
		opts := &server.Options{
			Host:   "localhost",
			Port:   port,
			NoLog:  true,
			NoSigs: true,
		}

		s, err := server.NewServer(opts)
		if err != nil {
			continue // Try next port
		}

		go s.Start()

		// Give it more time to start
		if !s.ReadyForConnections(10 * time.Second) {
			s.Shutdown()
			continue // Try next port
		}

		// Try to connect using the specific port
		url := fmt.Sprintf("nats://localhost:%d", port)
		nc, err := nats.Connect(url)
		if err != nil {
			s.Shutdown()
			continue // Try next port
		}

		return &NATSEventBus{
			server: s,
			conn:   nc,
		}, nil
	}
	
	return nil, fmt.Errorf("failed to start NATS server on any port: tried %v", ports)
}

// Publish sends an event to the specified subject
func (n *NATSEventBus) Publish(subject string, data interface{}) error {
	if subject == "" {
		return fmt.Errorf("subject cannot be empty")
	}
	if data == nil {
		return fmt.Errorf("data cannot be nil")
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %w", err)
	}

	if err := n.conn.Publish(subject, jsonData); err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}
	return nil
}

// Subscribe registers a handler for events on the specified subject
func (n *NATSEventBus) Subscribe(subject string, handler func(data []byte)) error {
	if subject == "" {
		return fmt.Errorf("subject cannot be empty")
	}
	if handler == nil {
		return fmt.Errorf("handler cannot be nil")
	}

	_, err := n.conn.Subscribe(subject, func(m *nats.Msg) {
		handler(m.Data)
	})
	if err != nil {
		return fmt.Errorf("failed to subscribe to subject %s: %w", subject, err)
	}
	return nil
}

// Close gracefully shuts down the event bus
func (n *NATSEventBus) Close() error {
	var lastErr error

	if n.conn != nil {
		n.conn.Close()
	}
	if n.server != nil {
		n.server.Shutdown()
		// Wait for server to shutdown gracefully
		n.server.WaitForShutdown()
	}

	return lastErr
}
