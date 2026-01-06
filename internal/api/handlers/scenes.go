package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/mantiz/prompt-universe/internal/api/middleware"
	"github.com/mantiz/prompt-universe/internal/models"
	"github.com/mantiz/prompt-universe/internal/services"
)

type SceneHandler struct {
	sceneService *services.SceneService
}

func NewSceneHandler(sceneService *services.SceneService) *SceneHandler {
	return &SceneHandler{
		sceneService: sceneService,
	}
}

// CreateScene handles POST /api/scenes
func (h *SceneHandler) CreateScene(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		// For MVP/testing: use a default designer ID
		// TODO: Implement proper authentication
		userID = "default-designer"
	}

	var req models.CreateSceneRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	scene, err := h.sceneService.CreateScene(r.Context(), req, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(scene)
}

// PublishScene handles POST /api/scenes/:id/publish
func (h *SceneHandler) PublishScene(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		// For MVP/testing: use a default designer ID
		// TODO: Implement proper authentication
		userID = "default-designer"
	}

	sceneID := chi.URLParam(r, "id")
	if sceneID == "" {
		http.Error(w, "Missing scene ID", http.StatusBadRequest)
		return
	}

	if err := h.sceneService.PublishScene(r.Context(), sceneID, userID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "published"})
}

// GetScene handles GET /api/scenes/:id
func (h *SceneHandler) GetScene(w http.ResponseWriter, r *http.Request) {
	sceneID := chi.URLParam(r, "id")
	if sceneID == "" {
		http.Error(w, "Missing scene ID", http.StatusBadRequest)
		return
	}

	scene, err := h.sceneService.GetScene(r.Context(), sceneID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(scene)
}

// ListScenes handles GET /api/scenes
func (h *SceneHandler) ListScenes(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	scenes, err := h.sceneService.ListScenes(r.Context(), limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"scenes": scenes,
		"limit":  limit,
		"offset": offset,
	})
}
