package auth

import (
	"context"
	"net/http"
	"strings"
)

type contextKey string

const UserContextKey contextKey = "user"

// AuthMiddleware validates JWT tokens from cookies or Authorization header
func AuthMiddleware(authService *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var token string

			// Try to get token from cookie first
			if cookie, err := r.Cookie("auth_token"); err == nil {
				token = cookie.Value
			}

			// If no cookie, try Authorization header
			if token == "" {
				authHeader := r.Header.Get("Authorization")
				if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
					token = strings.TrimPrefix(authHeader, "Bearer ")
				}
			}

			if token == "" {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}

			// Validate token
			claims, err := authService.ValidateToken(token)
			if err != nil {
				// Clear invalid cookie
				http.SetCookie(w, &http.Cookie{
					Name:     "auth_token",
					Value:    "",
					MaxAge:   -1,
					HttpOnly: true,
					Secure:   false, // Set to true in production with HTTPS
					SameSite: http.SameSiteLaxMode,
					Path:     "/",
				})
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}

			// Add user info to context
			ctx := context.WithValue(r.Context(), UserContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuthMiddleware adds user info to context if token is valid, but doesn't redirect
func OptionalAuthMiddleware(authService *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var token string

			// Try to get token from cookie first
			if cookie, err := r.Cookie("auth_token"); err == nil {
				token = cookie.Value
			}

			// If no cookie, try Authorization header
			if token == "" {
				authHeader := r.Header.Get("Authorization")
				if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
					token = strings.TrimPrefix(authHeader, "Bearer ")
				}
			}

			if token != "" {
				// Validate token
				if claims, err := authService.ValidateToken(token); err == nil {
					// Add user info to context
					ctx := context.WithValue(r.Context(), UserContextKey, claims)
					r = r.WithContext(ctx)
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

// GetUserFromContext extracts user claims from request context
func GetUserFromContext(ctx context.Context) (*JWTClaims, bool) {
	user, ok := ctx.Value(UserContextKey).(*JWTClaims)
	return user, ok
}

// RequireAuthRedirect redirects to login if not authenticated
func RequireAuthRedirect(authService *Service, loginPath string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var token string

			// Try to get token from cookie first
			if cookie, err := r.Cookie("auth_token"); err == nil {
				token = cookie.Value
			}

			// If no cookie, try Authorization header
			if token == "" {
				authHeader := r.Header.Get("Authorization")
				if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
					token = strings.TrimPrefix(authHeader, "Bearer ")
				}
			}

			if token == "" {
				http.Redirect(w, r, loginPath, http.StatusSeeOther)
				return
			}

			// Validate token
			claims, err := authService.ValidateToken(token)
			if err != nil {
				// Clear invalid cookie
				http.SetCookie(w, &http.Cookie{
					Name:     "auth_token",
					Value:    "",
					MaxAge:   -1,
					HttpOnly: true,
					Secure:   false, // Set to true in production with HTTPS
					SameSite: http.SameSiteLaxMode,
					Path:     "/",
				})
				http.Redirect(w, r, loginPath, http.StatusSeeOther)
				return
			}

			// Add user info to context
			ctx := context.WithValue(r.Context(), UserContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}