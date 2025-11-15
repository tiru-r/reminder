package eventbus

import (
	"encoding/json"
	"sync"
)

// InMemoryEventBus implements EventBus using in-memory channels
type InMemoryEventBus struct {
	handlers map[string][]func(data []byte)
	mu       sync.RWMutex
}

// NewInMemoryEventBus creates a new in-memory event bus
func NewInMemoryEventBus() *InMemoryEventBus {
	return &InMemoryEventBus{
		handlers: make(map[string][]func(data []byte)),
	}
}

// Publish sends an event to the specified subject
func (e *InMemoryEventBus) Publish(subject string, data interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	e.mu.RLock()
	handlers, exists := e.handlers[subject]
	e.mu.RUnlock()

	if !exists {
		return nil // No handlers registered
	}

	// Execute handlers asynchronously
	go func() {
		for _, handler := range handlers {
			go handler(jsonData)
		}
	}()

	return nil
}

// Subscribe registers a handler for events on the specified subject
func (e *InMemoryEventBus) Subscribe(subject string, handler func(data []byte)) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.handlers[subject] = append(e.handlers[subject], handler)
	return nil
}

// Close gracefully shuts down the event bus
func (e *InMemoryEventBus) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.handlers = make(map[string][]func(data []byte))
	return nil
}