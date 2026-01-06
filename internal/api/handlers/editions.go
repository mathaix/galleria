package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/mantiz/prompt-universe/internal/api/middleware"
	"github.com/mantiz/prompt-universe/internal/services"
)

type EditionHandler struct {
	editionService *services.EditionService
}

func NewEditionHandler(editionService *services.EditionService) *EditionHandler {
	return &EditionHandler{
		editionService: editionService,
	}
}

// MintEdition handles POST /api/scenes/:id/mint
func (h *EditionHandler) MintEdition(w http.ResponseWriter, r *http.Request) {
	// Use optional auth to allow default user
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		userID = "default-user"
	}

	sceneID := chi.URLParam(r, "id")
	if sceneID == "" {
		http.Error(w, "Missing scene ID", http.StatusBadRequest)
		return
	}

	// Parse request body
	var req struct {
		FilledPrompt string `json:"filled_prompt"`
		ImageURL     string `json:"image_url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.FilledPrompt == "" || req.ImageURL == "" {
		http.Error(w, "filled_prompt and image_url are required", http.StatusBadRequest)
		return
	}

	edition, err := h.editionService.MintEdition(r.Context(), sceneID, userID, req.FilledPrompt, req.ImageURL)
	if err != nil {
		// Check if it's a duplicate error
		if strings.HasPrefix(err.Error(), "DUPLICATE:") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":     strings.TrimPrefix(err.Error(), "DUPLICATE:"),
				"duplicate": true,
			})
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"edition": edition,
	})
}

// GetEdition handles GET /api/editions/:id
func (h *EditionHandler) GetEdition(w http.ResponseWriter, r *http.Request) {
	editionID := chi.URLParam(r, "id")
	if editionID == "" {
		http.Error(w, "Missing edition ID", http.StatusBadRequest)
		return
	}

	edition, err := h.editionService.GetEdition(r.Context(), editionID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(edition)
}

// ListEditionsByScene handles GET /api/scenes/:id/editions (gallery)
func (h *EditionHandler) ListEditionsByScene(w http.ResponseWriter, r *http.Request) {
	sceneID := chi.URLParam(r, "id")
	if sceneID == "" {
		http.Error(w, "Missing scene ID", http.StatusBadRequest)
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	editions, err := h.editionService.ListEditionsByScene(r.Context(), sceneID, limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"editions": editions,
		"limit":    limit,
		"offset":   offset,
	})
}

// ListMyEditions handles GET /api/me/editions
func (h *EditionHandler) ListMyEditions(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	editions, err := h.editionService.ListEditionsByOwner(r.Context(), userID, limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"editions": editions,
		"limit":    limit,
		"offset":   offset,
	})
}

// ListAllEditions handles GET /api/editions (collections page)
func (h *EditionHandler) ListAllEditions(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	designerFilter := r.URL.Query().Get("designer")
	userFilter := r.URL.Query().Get("user")

	editions, err := h.editionService.ListAllEditions(r.Context(), limit, offset, designerFilter, userFilter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"editions": editions,
		"limit":    limit,
		"offset":   offset,
	})
}
