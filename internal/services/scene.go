package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	"gorm.io/gorm"
	"github.com/mantiz/prompt-universe/internal/database"
	"github.com/mantiz/prompt-universe/internal/models"
)

type SceneService struct {
	db      *gorm.DB
	storage *StorageService
}

func NewSceneService(db *gorm.DB, storage *StorageService) *SceneService {
	return &SceneService{
		db:      db,
		storage: storage,
	}
}

// CreateScene creates a new scene with deck generation
func (s *SceneService) CreateScene(ctx context.Context, req models.CreateSceneRequest, designerID string) (*models.Scene, error) {
	// Generate scene ID
	sceneID := generateID()

	// Handle constraint-fill templates (simpler approach)
	var deck models.JSONB
	var specJSON models.JSONB
	var err error

	if len(req.ConstraintSlots) > 0 {
		// Constraint-fill template: store slots, skip deck generation for now
		specJSON = models.JSONB{
			"constraint_slots": req.ConstraintSlots,
		}
		// Empty deck - will be generated on-demand during mint
		deck = models.JSONB{}
	} else {
		// Original vocab-based approach
		deck, err = s.generateDeck(req.Slots, req.Vocab, req.SupplyTotal)
		if err != nil {
			return nil, fmt.Errorf("generate deck: %w", err)
		}
		specJSON = models.JSONB{
			"slots": req.Slots,
			"vocab": req.Vocab,
		}
	}

	// Handle base image upload if provided
	var baseImageURL *string
	if req.BaseImage != nil && *req.BaseImage != "" {
		// TODO: Handle base64 or URL upload
		// For now, store as-is
		baseImageURL = req.BaseImage
	}

	// Generate deterministic deck seed
	deckSeed := generateID()

	// Marshal JSON fields to strings for GORM
	specJSONStr, err := json.Marshal(specJSON)
	if err != nil {
		return nil, fmt.Errorf("marshal spec json: %w", err)
	}

	deckJSONStr, err := json.Marshal(deck)
	if err != nil {
		return nil, fmt.Errorf("marshal deck json: %w", err)
	}

	// Create GORM scene model
	dbScene := &database.Scene{
		SceneID:      sceneID,
		DesignerID:   designerID,
		Title:        req.Title,
		Description:  req.Description,
		BaseImageURL: baseImageURL,
		Template:     req.Template,
		StyleTail:    req.StyleTail,
		SpecJSON:     string(specJSONStr),
		SupplyTotal:  req.SupplyTotal,
		MintedCount:  0,
		DeckSeed:     deckSeed,
		DeckJSON:     string(deckJSONStr),
		Status:       "DRAFT",
	}

	// Insert into database using GORM
	if err := s.db.WithContext(ctx).Create(dbScene).Error; err != nil {
		return nil, fmt.Errorf("insert scene: %w", err)
	}

	// Convert back to models.Scene for return
	scene := &models.Scene{
		SceneID:      dbScene.SceneID,
		DesignerID:   dbScene.DesignerID,
		Title:        dbScene.Title,
		Description:  dbScene.Description,
		BaseImageURL: dbScene.BaseImageURL,
		Template:     dbScene.Template,
		StyleTail:    dbScene.StyleTail,
		SpecJSON:     specJSON,
		SupplyTotal:  dbScene.SupplyTotal,
		MintedCount:  dbScene.MintedCount,
		DeckSeed:     dbScene.DeckSeed,
		DeckJSON:     deck,
		Status:       dbScene.Status,
		CreatedAt:    dbScene.CreatedAt,
		UpdatedAt:    dbScene.UpdatedAt,
	}

	return scene, nil
}

// PublishScene marks a scene as published
func (s *SceneService) PublishScene(ctx context.Context, sceneID, designerID string) error {
	result := s.db.WithContext(ctx).Model(&database.Scene{}).
		Where("scene_id = ? AND designer_id = ? AND status = ?", sceneID, designerID, "DRAFT").
		Update("status", "PUBLISHED")

	if result.Error != nil {
		return fmt.Errorf("update scene: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("scene not found or already published")
	}

	return nil
}

// GetScene retrieves a scene by ID
func (s *SceneService) GetScene(ctx context.Context, sceneID string) (*models.Scene, error) {
	var dbScene database.Scene
	if err := s.db.WithContext(ctx).Where("scene_id = ?", sceneID).First(&dbScene).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("scene not found")
		}
		return nil, fmt.Errorf("query scene: %w", err)
	}

	// Unmarshal JSON fields
	var specJSON models.JSONB
	if err := json.Unmarshal([]byte(dbScene.SpecJSON), &specJSON); err != nil {
		return nil, fmt.Errorf("unmarshal spec json: %w", err)
	}

	var deckJSON models.JSONB
	if err := json.Unmarshal([]byte(dbScene.DeckJSON), &deckJSON); err != nil {
		return nil, fmt.Errorf("unmarshal deck json: %w", err)
	}

	scene := &models.Scene{
		SceneID:      dbScene.SceneID,
		DesignerID:   dbScene.DesignerID,
		Title:        dbScene.Title,
		Description:  dbScene.Description,
		BaseImageURL: dbScene.BaseImageURL,
		Template:     dbScene.Template,
		StyleTail:    dbScene.StyleTail,
		SpecJSON:     specJSON,
		SupplyTotal:  dbScene.SupplyTotal,
		MintedCount:  dbScene.MintedCount,
		DeckSeed:     dbScene.DeckSeed,
		DeckJSON:     deckJSON,
		Status:       dbScene.Status,
		CreatedAt:    dbScene.CreatedAt,
		UpdatedAt:    dbScene.UpdatedAt,
	}

	return scene, nil
}

// ListScenes lists all published scenes
func (s *SceneService) ListScenes(ctx context.Context, limit, offset int) ([]*models.Scene, error) {
	var dbScenes []database.Scene
	if err := s.db.WithContext(ctx).
		Where("status = ?", "PUBLISHED").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&dbScenes).Error; err != nil {
		return nil, fmt.Errorf("query scenes: %w", err)
	}

	var scenes []*models.Scene
	for _, dbScene := range dbScenes {
		// Unmarshal JSON fields
		var specJSON models.JSONB
		if err := json.Unmarshal([]byte(dbScene.SpecJSON), &specJSON); err != nil {
			return nil, fmt.Errorf("unmarshal spec json: %w", err)
		}

		var deckJSON models.JSONB
		if err := json.Unmarshal([]byte(dbScene.DeckJSON), &deckJSON); err != nil {
			return nil, fmt.Errorf("unmarshal deck json: %w", err)
		}

		scene := &models.Scene{
			SceneID:      dbScene.SceneID,
			DesignerID:   dbScene.DesignerID,
			Title:        dbScene.Title,
			Description:  dbScene.Description,
			BaseImageURL: dbScene.BaseImageURL,
			Template:     dbScene.Template,
			StyleTail:    dbScene.StyleTail,
			SpecJSON:     specJSON,
			SupplyTotal:  dbScene.SupplyTotal,
			MintedCount:  dbScene.MintedCount,
			DeckSeed:     dbScene.DeckSeed,
			DeckJSON:     deckJSON,
			Status:       dbScene.Status,
			CreatedAt:    dbScene.CreatedAt,
			UpdatedAt:    dbScene.UpdatedAt,
		}
		scenes = append(scenes, scene)
	}

	return scenes, nil
}

// generateDeck creates a deck of unique combinations
func (s *SceneService) generateDeck(slots map[string]models.SlotDef, vocab map[string][]string, supply int) (models.JSONB, error) {
	// Validate that we have enough combinations
	totalCombos := 1
	for slotName := range slots {
		words, ok := vocab[slotName]
		if !ok {
			return nil, fmt.Errorf("missing vocab for slot: %s", slotName)
		}
		totalCombos *= len(words)
	}

	if totalCombos < supply {
		return nil, fmt.Errorf("not enough combinations: need %d, have %d", supply, totalCombos)
	}

	// Generate all possible combinations (simplified - for MVP)
	// In production, use a more efficient algorithm for large decks
	allCombos := s.generateAllCombinations(slots, vocab)

	// Shuffle and take first `supply` items
	shuffled := shuffleSlice(allCombos, supply)

	deck := make(models.JSONB)
	for i, combo := range shuffled {
		deck[fmt.Sprintf("%d", i)] = combo
	}

	return deck, nil
}

func (s *SceneService) generateAllCombinations(slots map[string]models.SlotDef, vocab map[string][]string) []map[string]string {
	// Simplified combination generator for MVP
	// TODO: Optimize for production
	var result []map[string]string
	slotNames := make([]string, 0, len(slots))
	for name := range slots {
		slotNames = append(slotNames, name)
	}

	if len(slotNames) == 0 {
		return result
	}

	// Generate combinations recursively
	s.generateCombosRecursive(slotNames, vocab, 0, make(map[string]string), &result)
	return result
}

func (s *SceneService) generateCombosRecursive(slotNames []string, vocab map[string][]string, index int, current map[string]string, result *[]map[string]string) {
	if index == len(slotNames) {
		// Copy current combo
		combo := make(map[string]string)
		for k, v := range current {
			combo[k] = v
		}
		*result = append(*result, combo)
		return
	}

	slotName := slotNames[index]
	words := vocab[slotName]

	for _, word := range words {
		current[slotName] = word
		s.generateCombosRecursive(slotNames, vocab, index+1, current, result)
	}
}

// FillTemplate fills a template with slot values
func FillTemplate(template string, combo map[string]string) string {
	result := template
	for slotName, value := range combo {
		placeholder := fmt.Sprintf("{%s}", slotName)
		result = strings.ReplaceAll(result, placeholder, value)
	}
	return result
}

// Helper functions
func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func shuffleSlice(slice []map[string]string, n int) []map[string]string {
	if n > len(slice) {
		n = len(slice)
	}

	// Fisher-Yates shuffle
	for i := len(slice) - 1; i > 0; i-- {
		jBig, _ := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		j := int(jBig.Int64())
		slice[i], slice[j] = slice[j], slice[i]
	}

	return slice[:n]
}
