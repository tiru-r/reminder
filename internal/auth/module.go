package auth

import (
	"net/http"

	"notes-reminder-app/internal/shared/database"
)

type Module struct {
	service  *Service
	handlers *Handlers
}

func NewModule(db database.Database) *Module {
	repo := NewRepository(db)
	service := NewService(repo)
	handlers := NewHandlers(service)

	return &Module{
		service:  service,
		handlers: handlers,
	}
}

func (m *Module) GetService() *Service {
	return m.service
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	// Auth pages
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			m.handlers.LoginPage(w, r)
		} else if r.Method == http.MethodPost {
			m.handlers.Login(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			m.handlers.RegisterPage(w, r)
		} else if r.Method == http.MethodPost {
			m.handlers.Register(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/logout", m.handlers.Logout)
	mux.HandleFunc("/profile", m.handlers.Profile)
}