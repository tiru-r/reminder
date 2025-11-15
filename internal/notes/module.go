package notes

import (
	"net/http"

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
	mux.HandleFunc("/notes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			m.handlers.GetAllNotes(w, r)
		case http.MethodPost:
			m.handlers.CreateNote(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/notes/new", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		m.handlers.NewNoteForm(w, r)
	})

	mux.HandleFunc("/notes/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path[len(r.URL.Path)-5:] == "/edit" {
			m.handlers.EditNoteForm(w, r)
			return
		}

		switch r.Method {
		case http.MethodGet:
			m.handlers.GetNote(w, r)
		case http.MethodPut:
			m.handlers.UpdateNote(w, r)
		case http.MethodPost:
			m.handlers.UpdateNote(w, r)
		case http.MethodDelete:
			m.handlers.DeleteNote(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
