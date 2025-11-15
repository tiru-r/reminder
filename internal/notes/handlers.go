package notes

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"notes-reminder-app/internal/auth"
	"notes-reminder-app/internal/shared/pagination"
	"notes-reminder-app/web/templates"
)

type Handlers struct {
	service *Service
}

func NewHandlers(service *Service) *Handlers {
	return &Handlers{service: service}
}

// Helper methods for HTTP handlers
func (h *Handlers) writeError(w http.ResponseWriter, message string, statusCode int) {
	http.Error(w, message, statusCode)
}

func (h *Handlers) writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
	}
}

func (h *Handlers) isJSONRequest(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json")
}

// convertToTemplateNote converts domain Note to template Note
func (h *Handlers) convertToTemplateNote(note *Note) *templates.Note {
	return &templates.Note{
		ID:        note.ID,
		Title:     note.Title,
		Content:   note.Content,
		CreatedAt: note.CreatedAt,
		UpdatedAt: note.UpdatedAt,
	}
}

// convertToTemplateNotes converts slice of domain Notes to template Notes
func (h *Handlers) convertToTemplateNotes(notes []*Note) []*templates.Note {
	templateNotes := make([]*templates.Note, len(notes))
	for i, note := range notes {
		templateNotes[i] = h.convertToTemplateNote(note)
	}
	return templateNotes
}

func (h *Handlers) extractIDFromPath(path, prefix string) (string, error) {
	if !strings.HasPrefix(path, prefix) {
		return "", fmt.Errorf("invalid path")
	}

	id := strings.TrimPrefix(path, prefix)
	if strings.Contains(id, "/") {
		id = strings.Split(id, "/")[0]
	}

	if id == "" {
		return "", fmt.Errorf("empty ID")
	}

	return id, nil
}

func (h *Handlers) CreateNote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get authenticated user
	user, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := r.ParseForm(); err != nil {
		h.writeError(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))

	if title == "" {
		h.writeError(w, "Title is required", http.StatusBadRequest)
		return
	}

	note, err := h.service.CreateNote(user.Username, title, content)
	if err != nil {
		log.Printf("Failed to create note: %v", err)
		h.writeError(w, "Failed to create note", http.StatusInternalServerError)
		return
	}

	if h.isJSONRequest(r) {
		h.writeJSON(w, note, http.StatusCreated)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templateNote := h.convertToTemplateNote(note)
	templates.NoteCard(templateNote).Render(r.Context(), w)
}

func (h *Handlers) GetAllNotes(w http.ResponseWriter, r *http.Request) {
	// Parse pagination parameters
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("page_size")
	
	page := 1
	pageSize := 6 // Default page size for grid layout
	
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	
	if pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 {
			pageSize = ps
		}
	}
	
	// Get authenticated user
	user, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	params := pagination.NewParams(page, pageSize)
	notes, paginationResult, err := h.service.GetNotesWithPaginationForUser(user.Username, params)
	if err != nil {
		http.Error(w, "Failed to fetch notes", http.StatusInternalServerError)
		return
	}

	if h.isJSONRequest(r) {
		response := map[string]interface{}{
			"notes":      notes,
			"pagination": paginationResult,
		}
		h.writeJSON(w, response, http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templateNotes := h.convertToTemplateNotes(notes)
	
	// Check if this is an HTMX request for pagination
	if r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-Target") == "notes-content" {
		templates.NotesPageContent(templateNotes, paginationResult).Render(r.Context(), w)
	} else {
		templates.NotesPage(templateNotes, paginationResult).Render(r.Context(), w)
	}
}

func (h *Handlers) GetNote(w http.ResponseWriter, r *http.Request) {
	// Get authenticated user
	user, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/notes/")
	if strings.Contains(id, "/") {
		id = strings.Split(id, "/")[0]
	}

	note, err := h.service.GetNote(user.Username, id)
	if err != nil {
		http.Error(w, "Note not found", http.StatusNotFound)
		return
	}

	// Check if client wants JSON response
	if h.isJSONRequest(r) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(note)
		return
	}

	// Render HTML page with edit/delete buttons
	w.Header().Set("Content-Type", "text/html")
	templateNote := h.convertToTemplateNote(note)
	templates.ViewNotePage(templateNote).Render(r.Context(), w)
}

func (h *Handlers) UpdateNote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get authenticated user
	user, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := h.extractIDFromPath(r.URL.Path, "/notes/")
	if err != nil {
		h.writeError(w, "Invalid note ID", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		h.writeError(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))

	if title == "" {
		h.writeError(w, "Title is required", http.StatusBadRequest)
		return
	}

	note, err := h.service.UpdateNote(user.Username, id, title, content)
	if err != nil {
		log.Printf("Failed to update note: %v", err)
		h.writeError(w, "Failed to update note", http.StatusInternalServerError)
		return
	}

	if h.isJSONRequest(r) {
		h.writeJSON(w, note, http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templateNote := h.convertToTemplateNote(note)
	templates.NoteCard(templateNote).Render(r.Context(), w)
}

func (h *Handlers) DeleteNote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get authenticated user
	user, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/notes/")

	err := h.service.DeleteNote(user.Username, id)
	if err != nil {
		http.Error(w, "Failed to delete note", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handlers) EditNoteForm(w http.ResponseWriter, r *http.Request) {
	// Get authenticated user
	user, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/notes/")
	id = strings.TrimSuffix(id, "/edit")

	note, err := h.service.GetNote(user.Username, id)
	if err != nil {
		http.Error(w, "Note not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templateNote := h.convertToTemplateNote(note)
	templates.EditNoteForm(templateNote).Render(r.Context(), w)
}

func (h *Handlers) NewNoteForm(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	templates.CreateNotePage().Render(r.Context(), w)
}
