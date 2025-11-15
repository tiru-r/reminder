package reminders

import (
	"net/http"
	"strings"

	"notes-reminder-app/internal/shared/database"
	"notes-reminder-app/internal/shared/eventbus"
)

type Module struct {
	service      *Service
	handlers     *Handlers
	eventHandler *EventHandler
}

func NewModule(db database.Database, eventBus eventbus.EventBus) *Module {
	repo := NewRepository(db)
	service := NewService(repo, eventBus)
	handlers := NewHandlers(service)
	eventHandler := NewEventHandler(service, eventBus)

	eventHandler.StartListening()

	return &Module{
		service:      service,
		handlers:     handlers,
		eventHandler: eventHandler,
	}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/reminders", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			m.handlers.GetAllReminders(w, r)
		case http.MethodPost:
			m.handlers.CreateReminder(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/reminders/new", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		m.handlers.NewReminderForm(w, r)
	})

	mux.HandleFunc("/reminders/upcoming", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		m.handlers.GetUpcomingReminders(w, r)
	})

	mux.HandleFunc("/reminders/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/edit") {
			m.handlers.EditReminderForm(w, r)
			return
		}

		if strings.HasSuffix(r.URL.Path, "/complete") {
			m.handlers.CompleteReminder(w, r)
			return
		}

		switch r.Method {
		case http.MethodGet:
			m.handlers.GetReminder(w, r)
		case http.MethodPut:
			m.handlers.UpdateReminder(w, r)
		case http.MethodPost:
			m.handlers.UpdateReminder(w, r)
		case http.MethodDelete:
			m.handlers.DeleteReminder(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
