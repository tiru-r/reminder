package reminders

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"notes-reminder-app/internal/auth"
	"notes-reminder-app/web/templates"
)

type Handlers struct {
	service *Service
}

func NewHandlers(service *Service) *Handlers {
	return &Handlers{service: service}
}

func (h *Handlers) writeError(w http.ResponseWriter, message string, statusCode int) {
	http.Error(w, message, statusCode)
}

func (h *Handlers) writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// log.Printf("Failed to encode JSON response: %v", err)
	}
}

func (h *Handlers) isJSONRequest(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json")
}

func (h *Handlers) convertToTemplateReminder(reminder *Reminder) *templates.Reminder {
	return &templates.Reminder{
		ID:        reminder.ID,
		Title:     reminder.Title,
		Content:   reminder.Content,
		DueDate:   reminder.DueDate,
		CreatedAt: reminder.CreatedAt,
		UpdatedAt: reminder.UpdatedAt,
		Completed: reminder.Completed,
	}
}

func (h *Handlers) convertToTemplateReminders(reminders []*Reminder) []*templates.Reminder {
	templateReminders := make([]*templates.Reminder, len(reminders))
	for i, reminder := range reminders {
		templateReminders[i] = h.convertToTemplateReminder(reminder)
	}
	return templateReminders
}

func (h *Handlers) CreateReminder(w http.ResponseWriter, r *http.Request) {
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
	dueDateStr := strings.TrimSpace(r.FormValue("due_date"))

	if title == "" {
		h.writeError(w, "Title is required", http.StatusBadRequest)
		return
	}

	var dueDate time.Time
	if dueDateStr != "" {
		var err error
		dueDate, err = time.Parse("2006-01-02T15:04", dueDateStr)
		if err != nil {
			h.writeError(w, "Invalid date format", http.StatusBadRequest)
			return
		}
	}

	reminder, err := h.service.CreateReminder(user.Username, title, content, dueDate)
	if err != nil {
		log.Printf("Failed to create reminder: %v", err)
		h.writeError(w, "Failed to create reminder", http.StatusInternalServerError)
		return
	}

	if h.isJSONRequest(r) {
		h.writeJSON(w, reminder, http.StatusCreated)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templateReminder := h.convertToTemplateReminder(reminder)
	templates.ReminderCard(templateReminder).Render(r.Context(), w)
}

func (h *Handlers) GetAllReminders(w http.ResponseWriter, r *http.Request) {
	// Get authenticated user
	user, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	reminders, err := h.service.GetAllRemindersForUser(user.Username)
	if err != nil {
		http.Error(w, "Failed to fetch reminders", http.StatusInternalServerError)
		return
	}

	if h.isJSONRequest(r) {
		h.writeJSON(w, reminders, http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templateReminders := h.convertToTemplateReminders(reminders)
	templates.RemindersPage(templateReminders).Render(r.Context(), w)
}

func (h *Handlers) GetReminder(w http.ResponseWriter, r *http.Request) {
	// Get authenticated user
	user, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/reminders/")
	if strings.Contains(id, "/") {
		id = strings.Split(id, "/")[0]
	}

	reminder, err := h.service.GetReminder(user.Username, id)
	if err != nil {
		http.Error(w, "Reminder not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reminder)
}

func (h *Handlers) UpdateReminder(w http.ResponseWriter, r *http.Request) {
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

	id := strings.TrimPrefix(r.URL.Path, "/reminders/")

	if err := r.ParseForm(); err != nil {
		h.writeError(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	dueDateStr := strings.TrimSpace(r.FormValue("due_date"))

	if title == "" {
		h.writeError(w, "Title is required", http.StatusBadRequest)
		return
	}

	var dueDate time.Time
	if dueDateStr != "" {
		var err error
		dueDate, err = time.Parse("2006-01-02T15:04", dueDateStr)
		if err != nil {
			h.writeError(w, "Invalid date format", http.StatusBadRequest)
			return
		}
	}

	reminder, err := h.service.UpdateReminder(user.Username, id, title, content, dueDate)
	if err != nil {
		log.Printf("Failed to update reminder: %v", err)
		h.writeError(w, "Failed to update reminder", http.StatusInternalServerError)
		return
	}

	if h.isJSONRequest(r) {
		h.writeJSON(w, reminder, http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templateReminder := h.convertToTemplateReminder(reminder)
	templates.ReminderCard(templateReminder).Render(r.Context(), w)
}

func (h *Handlers) CompleteReminder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get authenticated user
	user, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/reminders/")
	id = strings.TrimSuffix(id, "/complete")

	reminder, err := h.service.CompleteReminder(user.Username, id)
	if err != nil {
		http.Error(w, "Failed to complete reminder", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templateReminder := h.convertToTemplateReminder(reminder)
	templates.ReminderCard(templateReminder).Render(r.Context(), w)
}

func (h *Handlers) ToggleReminder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get authenticated user
	user, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/reminders/")
	id = strings.TrimSuffix(id, "/toggle")

	reminder, err := h.service.GetReminder(user.Username, id)
	if err != nil {
		http.Error(w, "Reminder not found", http.StatusNotFound)
		return
	}

	var updatedReminder *Reminder
	if reminder.Completed {
		updatedReminder, err = h.service.MarkIncomplete(user.Username, id)
	} else {
		updatedReminder, err = h.service.CompleteReminder(user.Username, id)
	}

	if err != nil {
		http.Error(w, "Failed to toggle reminder", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templateReminder := h.convertToTemplateReminder(updatedReminder)
	templates.ReminderCard(templateReminder).Render(r.Context(), w)
}

func (h *Handlers) NewReminderForm(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	templates.CreateReminderPage().Render(r.Context(), w)
}

func (h *Handlers) GetUpcomingReminders(w http.ResponseWriter, r *http.Request) {
	// Get authenticated user
	user, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	reminders, err := h.service.GetUpcomingRemindersForUser(user.Username)
	if err != nil {
		http.Error(w, "Failed to fetch upcoming reminders", http.StatusInternalServerError)
		return
	}

	if h.isJSONRequest(r) {
		h.writeJSON(w, reminders, http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templateReminders := h.convertToTemplateReminders(reminders)
	templates.UpcomingRemindersPage(templateReminders).Render(r.Context(), w)
}

func (h *Handlers) DeleteReminder(w http.ResponseWriter, r *http.Request) {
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

	id := strings.TrimPrefix(r.URL.Path, "/reminders/")

	err := h.service.DeleteReminder(user.Username, id)
	if err != nil {
		http.Error(w, "Failed to delete reminder", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handlers) EditReminderForm(w http.ResponseWriter, r *http.Request) {
	// Get authenticated user
	user, ok := auth.GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/reminders/")
	id = strings.TrimSuffix(id, "/edit")

	reminder, err := h.service.GetReminder(user.Username, id)
	if err != nil {
		http.Error(w, "Reminder not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templateReminder := h.convertToTemplateReminder(reminder)
	templates.EditReminderForm(templateReminder).Render(r.Context(), w)
}
