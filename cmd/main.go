package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"notes-reminder-app/internal/auth"
	"notes-reminder-app/internal/notes"
	"notes-reminder-app/internal/reminders"
	"notes-reminder-app/internal/shared/database"
	"notes-reminder-app/internal/shared/eventbus"
	"notes-reminder-app/web/templates"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := database.NewBadgerDB("./data")
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			log.Printf("Error closing database: %v", closeErr)
		}
	}()

	var eventBus eventbus.EventBus
	natsEventBus, err := eventbus.NewNATSEventBus()
	if err != nil {
		log.Printf("Failed to initialize NATS event bus: %v", err)
		log.Println("Falling back to in-memory event bus")
		eventBus = eventbus.NewInMemoryEventBus()
	} else {
		eventBus = natsEventBus
	}
	defer eventBus.Close()

	// Initialize modules
	authModule := auth.NewModule(db)
	authService := authModule.GetService()
	notesModule := notes.NewModule(db, eventBus)
	remindersModule := reminders.NewModule(db, eventBus)

	mux := http.NewServeMux()
	
	// Public routes (no auth required)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static/"))))
	authModule.RegisterRoutes(mux) // login, register, logout routes

	// Protected routes (require authentication)
	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("/", serveIndex)
	notesModule.RegisterRoutes(protectedMux)
	remindersModule.RegisterRoutes(protectedMux)

	// Apply auth middleware to protected routes
	mux.Handle("/", auth.RequireAuthRedirect(authService, "/login")(protectedMux))

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Println("Server starting on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("server failed to start: %w", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case <-quit:
		log.Println("Shutting down server...")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err)
	}

	log.Println("Server exited gracefully")
	return nil
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	templates.IndexPage().Render(r.Context(), w)
}
