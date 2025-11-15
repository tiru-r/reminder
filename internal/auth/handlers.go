package auth

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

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
		log.Printf("Failed to encode JSON response: %v", err)
	}
}

func (h *Handlers) isJSONRequest(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json")
}

func (h *Handlers) setAuthCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		MaxAge:   24 * 60 * 60, // 24 hours
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})
}

func (h *Handlers) clearAuthCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    "",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})
}

// LoginPage shows the login form
func (h *Handlers) LoginPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templates.LoginPage().Render(r.Context(), w)
}

// RegisterPage shows the registration form
func (h *Handlers) RegisterPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	templates.RegisterPage().Render(r.Context(), w)
}

// Login handles user login
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		h.writeError(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	req := LoginRequest{
		Username: strings.TrimSpace(r.FormValue("username")),
		Password: r.FormValue("password"),
	}

	user, token, err := h.service.Login(req)
	if err != nil {
		log.Printf("Login failed for user %s: %v", req.Username, err)
		if h.isJSONRequest(r) {
			h.writeJSON(w, map[string]string{"error": "Invalid credentials"}, http.StatusUnauthorized)
			return
		}
		// For HTML, redirect back to login with error
		http.Redirect(w, r, "/login?error=invalid_credentials", http.StatusSeeOther)
		return
	}

	// Set auth cookie
	h.setAuthCookie(w, token)

	if h.isJSONRequest(r) {
		response := map[string]interface{}{
			"user":  user,
			"token": token,
		}
		h.writeJSON(w, response, http.StatusOK)
		return
	}

	// Redirect to dashboard
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Register handles user registration
func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		h.writeError(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	req := RegisterRequest{
		Username: strings.TrimSpace(r.FormValue("username")),
		Email:    strings.TrimSpace(r.FormValue("email")),
		Password: r.FormValue("password"),
	}

	user, err := h.service.Register(req)
	if err != nil {
		log.Printf("Registration failed for user %s: %v", req.Username, err)
		if h.isJSONRequest(r) {
			h.writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}
		// For HTML, redirect back to register with error
		http.Redirect(w, r, "/register?error="+err.Error(), http.StatusSeeOther)
		return
	}

	// Auto-login after registration
	loginReq := LoginRequest{
		Username: req.Username,
		Password: req.Password,
	}
	
	_, token, err := h.service.Login(loginReq)
	if err != nil {
		log.Printf("Auto-login failed after registration for user %s: %v", req.Username, err)
		if h.isJSONRequest(r) {
			h.writeJSON(w, map[string]string{"error": "Registration successful but login failed"}, http.StatusInternalServerError)
			return
		}
		// Redirect to login page
		http.Redirect(w, r, "/login?message=registration_successful", http.StatusSeeOther)
		return
	}

	// Set auth cookie
	h.setAuthCookie(w, token)

	if h.isJSONRequest(r) {
		response := map[string]interface{}{
			"user":    user,
			"token":   token,
			"message": "Registration successful",
		}
		h.writeJSON(w, response, http.StatusCreated)
		return
	}

	// Redirect to dashboard
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Logout handles user logout
func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	// Clear auth cookie
	h.clearAuthCookie(w)

	if h.isJSONRequest(r) {
		h.writeJSON(w, map[string]string{"message": "Logged out successfully"}, http.StatusOK)
		return
	}

	// Redirect to login page
	http.Redirect(w, r, "/login?message=logged_out", http.StatusSeeOther)
}

// Profile handles getting user profile
func (h *Handlers) Profile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := GetUserFromContext(r.Context())
	if !ok {
		h.writeError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userDetails, err := h.service.GetUser(user.Username)
	if err != nil {
		log.Printf("Failed to get user profile for %s: %v", user.Username, err)
		h.writeError(w, "Failed to get user profile", http.StatusInternalServerError)
		return
	}

	if h.isJSONRequest(r) {
		h.writeJSON(w, userDetails, http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	authUser := &templates.AuthUser{
		Username:  userDetails.Username,
		Email:     userDetails.Email,
		CreatedAt: userDetails.CreatedAt,
	}
	templates.ProfilePage(authUser).Render(r.Context(), w)
}