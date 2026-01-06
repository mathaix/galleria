package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/mantiz/prompt-universe/internal/api/handlers"
	authMiddleware "github.com/mantiz/prompt-universe/internal/api/middleware"
	"github.com/mantiz/prompt-universe/internal/database"
)

func NewRouter(db *database.DB, sceneHandler *handlers.SceneHandler, editionHandler *handlers.EditionHandler, constraintFillHandler *handlers.ConstraintFillHandler, jwtSecret string) http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"}, // TODO: Configure for production
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		if db != nil {
			if err := db.Health(r.Context()); err != nil {
				http.Error(w, "Database unhealthy", http.StatusServiceUnavailable)
				return
			}
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// API routes
	r.Route("/api", func(r chi.Router) {
		// Constraint-fill template endpoints (always available)
		r.Post("/validate-slots", constraintFillHandler.ValidateSlots)
		r.Post("/generate-image", constraintFillHandler.GenerateImage)

		// Database-dependent routes (only if handlers are available)
		if sceneHandler != nil {
			// Public routes
			r.Get("/scenes", sceneHandler.ListScenes)
			r.Get("/scenes/{id}", sceneHandler.GetScene)

			// Scene management with optional auth (uses default designer if no auth)
			r.With(authMiddleware.OptionalAuthMiddleware(jwtSecret)).Post("/scenes", sceneHandler.CreateScene)
			r.With(authMiddleware.OptionalAuthMiddleware(jwtSecret)).Post("/scenes/{id}/publish", sceneHandler.PublishScene)
		}

		// Edition-dependent routes (only if edition handler is available)
		if editionHandler != nil {
			r.Get("/editions", editionHandler.ListAllEditions)
			r.Get("/scenes/{id}/editions", editionHandler.ListEditionsByScene)
			r.Get("/editions/{id}", editionHandler.GetEdition)

			// Minting with optional auth (uses default user if no auth)
			r.With(authMiddleware.OptionalAuthMiddleware(jwtSecret)).Post("/scenes/{id}/mint", editionHandler.MintEdition)

			// Protected routes (require auth)
			r.Group(func(r chi.Router) {
				r.Use(authMiddleware.AuthMiddleware(jwtSecret))

				// User editions
				r.Get("/me/editions", editionHandler.ListMyEditions)
			})
		}
	})

	return r
}
