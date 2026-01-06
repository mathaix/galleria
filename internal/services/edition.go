package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"
	"github.com/mantiz/prompt-universe/internal/database"
	"github.com/mantiz/prompt-universe/internal/models"
)

type EditionService struct {
	db *gorm.DB
}

func NewEditionService(db *gorm.DB) *EditionService {
	return &EditionService{
		db: db,
	}
}

// generatePromptHash creates a unique hash from the filled prompt
func generatePromptHash(prompt string) string {
	hash := sha256.Sum256([]byte(prompt))
	return hex.EncodeToString(hash[:])
}

// MintEdition mints a new edition with uniqueness checking
func (s *EditionService) MintEdition(ctx context.Context, sceneID, userID, filledPrompt, imageURL string) (*models.Edition, error) {
	// Generate hash from the filled prompt
	promptHash := generatePromptHash(filledPrompt)

	// Check if this exact combination has already been minted
	var existingEdition database.Edition
	err := s.db.WithContext(ctx).Where("scene_id = ? AND image_hash = ?", sceneID, promptHash).First(&existingEdition).Error

	if err == nil {
		// Edition with this prompt already exists
		ownerID := "unknown"
		if existingEdition.OwnerUserID != nil {
			ownerID = *existingEdition.OwnerUserID
		}
		return nil, fmt.Errorf("DUPLICATE:This exact combination has already been minted by %s (Edition #%d)", ownerID, existingEdition.Serial)
	} else if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("check duplicate: %w", err)
	}

	// Get scene and increment minted count atomically
	var dbScene database.Scene
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock the scene row
		if err := tx.Clauses().Where("scene_id = ?", sceneID).First(&dbScene).Error; err != nil {
			return fmt.Errorf("get scene: %w", err)
		}

		// Check supply
		if dbScene.MintedCount >= dbScene.SupplyTotal {
			return fmt.Errorf("sold out: all %d editions minted", dbScene.SupplyTotal)
		}

		// Increment minted count
		if err := tx.Model(&dbScene).Update("minted_count", gorm.Expr("minted_count + ?", 1)).Error; err != nil {
			return fmt.Errorf("increment minted count: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Create the edition
	serial := dbScene.MintedCount + 1
	editionID := generateID()

	// Store the slot values as JSON
	comboJSON, _ := json.Marshal(map[string]string{})

	dbEdition := &database.Edition{
		EditionID:   editionID,
		SceneID:     sceneID,
		Serial:      serial,
		ComboJSON:   string(comboJSON),
		PromptText:  filledPrompt,
		ImageURL:    imageURL,
		ImageHash:   promptHash,
		OwnerUserID: &userID,
		Status:      "MINTED",
	}

	if err := s.db.WithContext(ctx).Create(dbEdition).Error; err != nil {
		return nil, fmt.Errorf("create edition: %w", err)
	}

	// Convert to models.Edition
	var comboMap map[string]interface{}
	json.Unmarshal([]byte(dbEdition.ComboJSON), &comboMap)

	edition := &models.Edition{
		EditionID:   dbEdition.EditionID,
		SceneID:     dbEdition.SceneID,
		Serial:      dbEdition.Serial,
		ComboJSON:   comboMap,
		PromptText:  dbEdition.PromptText,
		ImageURL:    dbEdition.ImageURL,
		ImageHash:   dbEdition.ImageHash,
		OwnerUserID: dbEdition.OwnerUserID,
		Status:      dbEdition.Status,
		CreatedAt:   dbEdition.CreatedAt,
		UpdatedAt:   dbEdition.UpdatedAt,
	}

	return edition, nil
}

// GetEdition retrieves an edition by ID
func (s *EditionService) GetEdition(ctx context.Context, editionID string) (*models.Edition, error) {
	var dbEdition database.Edition
	if err := s.db.WithContext(ctx).Where("edition_id = ?", editionID).First(&dbEdition).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("edition not found")
		}
		return nil, fmt.Errorf("query edition: %w", err)
	}

	var comboMap map[string]interface{}
	json.Unmarshal([]byte(dbEdition.ComboJSON), &comboMap)

	edition := &models.Edition{
		EditionID:   dbEdition.EditionID,
		SceneID:     dbEdition.SceneID,
		Serial:      dbEdition.Serial,
		ComboJSON:   comboMap,
		PromptText:  dbEdition.PromptText,
		ImageURL:    dbEdition.ImageURL,
		ImageHash:   dbEdition.ImageHash,
		OwnerUserID: dbEdition.OwnerUserID,
		Status:      dbEdition.Status,
		CreatedAt:   dbEdition.CreatedAt,
		UpdatedAt:   dbEdition.UpdatedAt,
	}

	return edition, nil
}

// ListEditionsByScene lists all editions for a scene
func (s *EditionService) ListEditionsByScene(ctx context.Context, sceneID string, limit, offset int) ([]*models.Edition, error) {
	var dbEditions []database.Edition
	if err := s.db.WithContext(ctx).
		Where("scene_id = ?", sceneID).
		Order("serial ASC").
		Limit(limit).
		Offset(offset).
		Find(&dbEditions).Error; err != nil {
		return nil, fmt.Errorf("query editions: %w", err)
	}

	editions := make([]*models.Edition, 0, len(dbEditions))
	for _, dbEdition := range dbEditions {
		var comboMap map[string]interface{}
		json.Unmarshal([]byte(dbEdition.ComboJSON), &comboMap)

		edition := &models.Edition{
			EditionID:   dbEdition.EditionID,
			SceneID:     dbEdition.SceneID,
			Serial:      dbEdition.Serial,
			ComboJSON:   comboMap,
			PromptText:  dbEdition.PromptText,
			ImageURL:    dbEdition.ImageURL,
			ImageHash:   dbEdition.ImageHash,
			OwnerUserID: dbEdition.OwnerUserID,
			Status:      dbEdition.Status,
			CreatedAt:   dbEdition.CreatedAt,
			UpdatedAt:   dbEdition.UpdatedAt,
		}
		editions = append(editions, edition)
	}

	return editions, nil
}

// ListEditionsByOwner lists all editions owned by a user
func (s *EditionService) ListEditionsByOwner(ctx context.Context, userID string, limit, offset int) ([]*models.Edition, error) {
	var dbEditions []database.Edition
	if err := s.db.WithContext(ctx).
		Where("owner_user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&dbEditions).Error; err != nil {
		return nil, fmt.Errorf("query editions: %w", err)
	}

	editions := make([]*models.Edition, 0, len(dbEditions))
	for _, dbEdition := range dbEditions {
		var comboMap map[string]interface{}
		json.Unmarshal([]byte(dbEdition.ComboJSON), &comboMap)

		edition := &models.Edition{
			EditionID:   dbEdition.EditionID,
			SceneID:     dbEdition.SceneID,
			Serial:      dbEdition.Serial,
			ComboJSON:   comboMap,
			PromptText:  dbEdition.PromptText,
			ImageURL:    dbEdition.ImageURL,
			ImageHash:   dbEdition.ImageHash,
			OwnerUserID: dbEdition.OwnerUserID,
			Status:      dbEdition.Status,
			CreatedAt:   dbEdition.CreatedAt,
			UpdatedAt:   dbEdition.UpdatedAt,
		}
		editions = append(editions, edition)
	}

	return editions, nil
}

// ListAllEditions lists all editions (for collections page)
func (s *EditionService) ListAllEditions(ctx context.Context, limit, offset int, designerFilter, userFilter string) ([]*models.Edition, error) {
	query := s.db.WithContext(ctx)

	// Join with scenes table to get designer info
	query = query.Table("editions").
		Select("editions.*").
		Joins("LEFT JOIN scenes ON editions.scene_id = scenes.scene_id")

	// Apply filters
	if designerFilter != "" {
		query = query.Where("scenes.designer_id = ?", designerFilter)
	}
	if userFilter != "" {
		query = query.Where("editions.owner_user_id = ?", userFilter)
	}

	var dbEditions []database.Edition
	if err := query.
		Order("editions.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&dbEditions).Error; err != nil {
		return nil, fmt.Errorf("query editions: %w", err)
	}

	editions := make([]*models.Edition, 0, len(dbEditions))
	for _, dbEdition := range dbEditions {
		var comboMap map[string]interface{}
		json.Unmarshal([]byte(dbEdition.ComboJSON), &comboMap)

		edition := &models.Edition{
			EditionID:   dbEdition.EditionID,
			SceneID:     dbEdition.SceneID,
			Serial:      dbEdition.Serial,
			ComboJSON:   comboMap,
			PromptText:  dbEdition.PromptText,
			ImageURL:    dbEdition.ImageURL,
			ImageHash:   dbEdition.ImageHash,
			OwnerUserID: dbEdition.OwnerUserID,
			Status:      dbEdition.Status,
			CreatedAt:   dbEdition.CreatedAt,
			UpdatedAt:   dbEdition.UpdatedAt,
		}
		editions = append(editions, edition)
	}

	return editions, nil
}
