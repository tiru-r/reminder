package notes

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
	e.eventBus.Subscribe(events.ReminderTriggered, e.handleReminderTriggered)
}

func (e *EventHandler) handleReminderTriggered(data []byte) {
	var reminderEvent events.ReminderEvent
	if err := json.Unmarshal(data, &reminderEvent); err != nil {
		log.Printf("Failed to unmarshal reminder event: %v", err)
		return
	}

	// Create a note from the triggered reminder
	noteTitle := "Reminder: " + reminderEvent.Title
	noteContent := reminderEvent.Content + "\n\nOriginal due date: " + reminderEvent.DueDate.Format("Jan 2, 2006 3:04 PM")

	_, err := e.service.CreateNote(reminderEvent.UserID, noteTitle, noteContent)
	if err != nil {
		log.Printf("Failed to create note from reminder trigger: %v", err)
	} else {
		log.Printf("Created note from triggered reminder: %s for user: %s", reminderEvent.ID, reminderEvent.UserID)
	}
}
