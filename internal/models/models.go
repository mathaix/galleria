package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// JSONB is a custom type for PostgreSQL JSONB columns
type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, j)
}

// Scene represents a prompt universe scene
type Scene struct {
	SceneID      string     `json:"scene_id"`
	DesignerID   string     `json:"designer_id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	BaseImageURL *string    `json:"base_image_url,omitempty"`
	Template     string     `json:"template"`
	StyleTail    string     `json:"style_tail"`
	SpecJSON     JSONB      `json:"spec_json"` // slots, vocab, rules
	SupplyTotal  int        `json:"supply_total"`
	MintedCount  int        `json:"minted_count"`
	DeckSeed     string     `json:"deck_seed"`
	DeckJSON     JSONB      `json:"deck_json"` // precomputed combinations
	Status       string     `json:"status"`    // DRAFT, PUBLISHED
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Edition represents a minted scarce edition
type Edition struct {
	EditionID   string    `json:"edition_id"`
	SceneID     string    `json:"scene_id"`
	Serial      int       `json:"serial"`
	ComboJSON   JSONB     `json:"combo_json"`   // slot values for this edition
	PromptText  string    `json:"prompt_text"`  // filled template
	ImageURL    string    `json:"image_url"`
	ImageHash   string    `json:"image_hash"`
	OwnerUserID *string   `json:"owner_user_id,omitempty"`
	Status      string    `json:"status"` // MINTED, RENDER_FAILED
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Render represents a non-scarce play/render event (optional tracking)
type Render struct {
	RenderID   string    `json:"render_id"`
	SceneID    string    `json:"scene_id"`
	UserID     *string   `json:"user_id,omitempty"`
	ComboJSON  JSONB     `json:"combo_json"`
	PromptText string    `json:"prompt_text"`
	ImageURL   string    `json:"image_url"`
	CreatedAt  time.Time `json:"created_at"`
}

// User represents a basic user account
type User struct {
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateSceneRequest represents the request to create a scene
type CreateSceneRequest struct {
	Title        string                 `json:"title"`
	Description  string                 `json:"description"`
	BaseImage    *string                `json:"base_image,omitempty"` // base64 or URL
	Template     string                 `json:"template"`
	StyleTail    string                 `json:"style_tail"`
	Slots        map[string]SlotDef     `json:"slots,omitempty"`
	Vocab        map[string][]string    `json:"vocab,omitempty"`
	SupplyTotal  int                    `json:"supply_total"`
	// Constraint-fill specific fields (simpler approach)
	ConstraintSlots []ConstraintSlotDef  `json:"constraint_slots,omitempty"`
}

type SlotDef struct {
	Count    int `json:"count"`
	MaxWords int `json:"max_words"`
}

type ConstraintSlotDef struct {
	ID      string   `json:"id"`
	Len     int      `json:"len"`
	Rule    string   `json:"rule"`
	Options []string `json:"options,omitempty"`
}

// RenderResponse represents a play/render response
type RenderResponse struct {
	ImageURL   string            `json:"image_url"`
	PromptText string            `json:"prompt_text"`
	Combo      map[string]string `json:"combo"`
}

// MintResponse represents a mint response
type MintResponse struct {
	Edition *Edition `json:"edition"`
}
