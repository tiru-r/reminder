package reminders

import (
	"encoding/json"
	"log"

	"notes-reminder-app/internal/shared/eventbus"
	"notes-reminder-app/internal/shared/events"
)

type EventHandler struct {
	service  *Service
	eventBus eventbus.EventBus
}

func NewEventHandler(service *Service, eventBus eventbus.EventBus) *EventHandler {
	return &EventHandler{
		service:  service,
		eventBus: eventBus,
	}
}

func (e *EventHandler) StartListening() {
	e.eventBus.Subscribe(events.NoteCreated, e.handleNoteCreated)
	e.eventBus.Subscribe(events.NoteUpdated, e.handleNoteUpdated)
	e.eventBus.Subscribe(events.NoteDeleted, e.handleNoteDeleted)
}

func (e *EventHandler) handleNoteCreated(data []byte) {
	var noteEvent events.NoteEvent
	if err := json.Unmarshal(data, &noteEvent); err != nil {
		log.Printf("Failed to unmarshal note created event: %v", err)
		return
	}

	log.Printf("Note created: %s - %s", noteEvent.ID, noteEvent.Title)
}

func (e *EventHandler) handleNoteUpdated(data []byte) {
	var noteEvent events.NoteEvent
	if err := json.Unmarshal(data, &noteEvent); err != nil {
		log.Printf("Failed to unmarshal note updated event: %v", err)
		return
	}

	log.Printf("Note updated: %s - %s", noteEvent.ID, noteEvent.Title)
}

func (e *EventHandler) handleNoteDeleted(data []byte) {
	var noteEvent events.NoteEvent
	if err := json.Unmarshal(data, &noteEvent); err != nil {
		log.Printf("Failed to unmarshal note deleted event: %v", err)
		return
	}

	log.Printf("Note deleted: %s - %s", noteEvent.ID, noteEvent.Title)
}
