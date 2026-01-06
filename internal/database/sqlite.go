package database

import (
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Scene represents a scene/template in the database
type Scene struct {
	SceneID      string    `gorm:"primaryKey;column:scene_id"`
	DesignerID   string    `gorm:"column:designer_id;not null"`
	Title        string    `gorm:"column:title;not null"`
	Description  string    `gorm:"column:description"`
	BaseImageURL *string   `gorm:"column:base_image_url"`
	Template     string    `gorm:"column:template;not null"`
	StyleTail    string    `gorm:"column:style_tail"`
	SpecJSON     string    `gorm:"column:spec_json;not null"` // JSON string
	SupplyTotal  int       `gorm:"column:supply_total;not null"`
	MintedCount  int       `gorm:"column:minted_count;not null;default:0"`
	DeckSeed     string    `gorm:"column:deck_seed;not null"`
	DeckJSON     string    `gorm:"column:deck_json;not null"` // JSON string
	Status       string    `gorm:"column:status;not null"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

// TableName specifies the table name for Scene
func (Scene) TableName() string {
	return "scenes"
}

// Edition represents a minted edition in the database
type Edition struct {
	EditionID   string    `gorm:"primaryKey;column:edition_id"`
	SceneID     string    `gorm:"column:scene_id;not null;index:idx_editions_scene"`
	Serial      int       `gorm:"column:serial;not null"`
	ComboJSON   string    `gorm:"column:combo_json;not null"` // JSON string
	PromptText  string    `gorm:"column:prompt_text;not null"`
	ImageURL    string    `gorm:"column:image_url;not null"`
	ImageHash   string    `gorm:"column:image_hash;not null"`
	OwnerUserID *string   `gorm:"column:owner_user_id;index:idx_editions_owner"`
	Status      string    `gorm:"column:status;not null"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

// TableName specifies the table name for Edition
func (Edition) TableName() string {
	return "editions"
}

// NewGormDB initializes a GORM database connection with SQLite
func NewGormDB(dbPath string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Auto-migrate the schema
	if err := db.AutoMigrate(&Scene{}, &Edition{}); err != nil {
		return nil, err
	}

	return db, nil
}
