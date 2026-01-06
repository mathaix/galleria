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

	"gorm.io/gorm"
	"github.com/mantiz/prompt-universe/internal/api"
	"github.com/mantiz/prompt-universe/internal/api/handlers"
	"github.com/mantiz/prompt-universe/internal/config"
	"github.com/mantiz/prompt-universe/internal/database"
	"github.com/mantiz/prompt-universe/internal/services"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log.Printf("Starting Prompt Universe API server...")
	log.Printf("Environment: %s", cfg.Environment)

	// Initialize database (optional for constraint-fill endpoints)
	var gormDB *gorm.DB
	if cfg.DatabaseURL != "" {
		db, err := database.NewGormDB(cfg.DatabaseURL)
		if err != nil {
			log.Printf("Warning: database connection failed: %v", err)
			log.Printf("Running with limited functionality (constraint-fill endpoints only)")
		} else {
			gormDB = db
			log.Printf("Connected to SQLite database: %s", cfg.DatabaseURL)
		}
	} else {
		log.Printf("No database configured, running with limited functionality")
	}

	// Initialize constraint-fill handler (always available)
	constraintFillHandler := handlers.NewConstraintFillHandler(cfg)

	// Initialize database-dependent services (optional)
	var sceneHandler *handlers.SceneHandler
	var editionHandler *handlers.EditionHandler
	var db *database.DB

	if gormDB != nil {
		// For SQLite, we don't need GCS storage - images will be stored as data URLs
		sceneService := services.NewSceneService(gormDB, nil)
		sceneHandler = handlers.NewSceneHandler(sceneService)
		log.Printf("Initialized scene service with GORM SQLite")

		// Initialize edition service
		editionService := services.NewEditionService(gormDB)
		editionHandler = handlers.NewEditionHandler(editionService)
		log.Printf("Initialized edition service with GORM SQLite")

		// Create a minimal DB wrapper for compatibility
		db = &database.DB{}
	}

	// Create router
	router := api.NewRouter(db, sceneHandler, editionHandler, constraintFillHandler, cfg.JWTSecret)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("API server listening on port %s", cfg.Port)
		serverErrors <- server.ListenAndServe()
	}()

	// Wait for interrupt signal or server error
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)
	case sig := <-shutdown:
		log.Printf("Received signal %v, starting graceful shutdown", sig)

		// Give outstanding requests 30 seconds to complete
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			server.Close()
			return fmt.Errorf("could not stop server gracefully: %w", err)
		}
	}

	log.Printf("Server stopped")
	return nil
}
